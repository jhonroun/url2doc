package renderservice

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type endpointInfo struct {
	RenderURL string
	HealthURL string
	Host      string
	Port      string
	Local     bool
}

// EnsureLocal verifies that render service is reachable. If endpoint points to localhost
// and service is down, it bootstraps dependencies on first run and starts local service.
// Returned stop function must be called by caller.
func EnsureLocal(ctx context.Context, renderEndpoint string, requestTimeout time.Duration) (func(), error) {
	info, err := parseEndpoint(renderEndpoint)
	if err != nil {
		return func() {}, err
	}
	if !info.Local {
		return func() {}, nil
	}

	healthTimeout := requestTimeout
	if healthTimeout <= 0 || healthTimeout > 3*time.Second {
		healthTimeout = 3 * time.Second
	}

	ok, _ := checkHealth(ctx, info.HealthURL, healthTimeout)
	if ok {
		return func() {}, nil
	}

	root, err := findProjectRoot()
	if err != nil {
		return func() {}, fmt.Errorf("render service is down at %s and project root was not found for auto-start: %w", info.RenderURL, err)
	}

	if err := ensureVenv(ctx, root); err != nil {
		return func() {}, err
	}

	cmd, done, err := startLocalService(root, info, requestTimeout)
	if err != nil {
		return func() {}, err
	}

	startDeadline := time.Now().Add(60 * time.Second)
	for {
		if time.Now().After(startDeadline) {
			stopProcess(cmd, done, 2*time.Second)
			return func() {}, fmt.Errorf(
				"failed to start render service at %s; check logs: %s, %s",
				info.HealthURL,
				filepath.Join(root, ".url2doc-render.out.log"),
				filepath.Join(root, ".url2doc-render.err.log"),
			)
		}

		ok, _ = checkHealth(ctx, info.HealthURL, healthTimeout)
		if ok {
			break
		}

		select {
		case <-ctx.Done():
			stopProcess(cmd, done, 2*time.Second)
			return func() {}, ctx.Err()
		case <-time.After(400 * time.Millisecond):
		}
	}

	return func() {
		stopProcess(cmd, done, 2*time.Second)
	}, nil
}

func parseEndpoint(raw string) (endpointInfo, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return endpointInfo{}, errors.New("render endpoint is empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return endpointInfo{}, fmt.Errorf("parse render endpoint: %w", err)
	}
	if u.Scheme == "" {
		u.Scheme = "http"
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return endpointInfo{}, fmt.Errorf("unsupported render endpoint scheme: %s", u.Scheme)
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return endpointInfo{}, errors.New("render endpoint host is empty")
	}
	port := strings.TrimSpace(u.Port())
	if port == "" {
		if u.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	local := isLocalHost(host)

	healthURL := (&url.URL{
		Scheme: u.Scheme,
		Host:   net.JoinHostPort(host, port),
		Path:   "/health",
	}).String()
	return endpointInfo{
		RenderURL: raw,
		HealthURL: healthURL,
		Host:      host,
		Port:      port,
		Local:     local,
	}, nil
}

func isLocalHost(host string) bool {
	switch strings.ToLower(strings.TrimSpace(host)) {
	case "localhost", "127.0.0.1", "::1":
		return true
	default:
		return false
	}
}

func checkHealth(ctx context.Context, healthURL string, timeout time.Duration) (bool, error) {
	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
	if err != nil {
		return false, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300, nil
}

func findProjectRoot() (string, error) {
	candidates := make([]string, 0, 16)

	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, parentChain(cwd, 5)...)
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, parentChain(filepath.Dir(exe), 5)...)
	}

	seen := make(map[string]struct{}, len(candidates))
	for _, dir := range candidates {
		dir = filepath.Clean(dir)
		if _, ok := seen[dir]; ok {
			continue
		}
		seen[dir] = struct{}{}
		if fileExists(filepath.Join(dir, "python", "render_service", "app.py")) &&
			fileExists(filepath.Join(dir, "scripts", "bootstrap_render.ps1")) {
			return dir, nil
		}
	}
	return "", errors.New("root with scripts/bootstrap_render.ps1 and python/render_service/app.py not found")
}

func parentChain(start string, depth int) []string {
	out := make([]string, 0, depth+1)
	cur := filepath.Clean(start)
	for i := 0; i <= depth; i++ {
		out = append(out, cur)
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return out
}

func ensureVenv(ctx context.Context, root string) error {
	venvPy := venvPythonPath(root)
	if fileExists(venvPy) {
		return nil
	}

	if runtime.GOOS == "windows" {
		bootstrap := filepath.Join(root, "scripts", "bootstrap_render.ps1")
		if err := runCommand(ctx, root, "powershell", "-ExecutionPolicy", "Bypass", "-File", bootstrap); err != nil {
			return fmt.Errorf(
				"render service bootstrap failed: %w\n"+
					"  Script: %s\n"+
					"  Tip: run `make setup` from the project root, or run the script manually in PowerShell.",
				err, bootstrap,
			)
		}
		if !fileExists(venvPy) {
			return fmt.Errorf(
				"bootstrap completed but Python executable not found at: %s\n"+
					"  The bootstrap script may have failed silently. Check its output or run `make setup` manually.",
				venvPy,
			)
		}
		return nil
	}

	python, err := resolvePython()
	if err != nil {
		return fmt.Errorf("resolve python: %w", err)
	}
	venvPath := filepath.Join(root, "python", ".venv")
	reqPath := filepath.Join(root, "python", "render_service", "requirements.txt")
	if err := runCommand(ctx, root, python, "-m", "venv", venvPath); err != nil {
		return fmt.Errorf("create virtual environment: %w", err)
	}
	if err := runCommand(ctx, root, venvPy, "-m", "pip", "install", "--upgrade", "pip"); err != nil {
		return fmt.Errorf("upgrade pip: %w", err)
	}
	if err := runCommand(ctx, root, venvPy, "-m", "pip", "install", "-r", reqPath); err != nil {
		return fmt.Errorf("install requirements: %w", err)
	}
	if strings.TrimSpace(os.Getenv("URL2DOC_INSTALL_PLAYWRIGHT_BROWSER")) != "0" {
		if err := runCommand(ctx, root, venvPy, "-m", "playwright", "install", "firefox"); err != nil {
			return fmt.Errorf("install playwright browser: %w", err)
		}
	}
	return nil
}

func resolvePython() (string, error) {
	for _, candidate := range []string{"python3", "python"} {
		if path, err := exec.LookPath(candidate); err == nil {
			return path, nil
		}
	}
	return "", errors.New(
		"python3 (or python) is not available in PATH\n" +
			"  Install Python 3.9+ from https://python.org/downloads and ensure it is in PATH,\n" +
			"  then re-run url2doc or run `make setup` to set up the render service.",
	)
}

func venvPythonPath(root string) string {
	if runtime.GOOS == "windows" {
		return filepath.Join(root, "python", ".venv", "Scripts", "python.exe")
	}
	return filepath.Join(root, "python", ".venv", "bin", "python")
}

func runCommand(ctx context.Context, workdir, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = workdir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s failed: %w\n%s", name, strings.Join(args, " "), err, string(out))
	}
	return nil
}

func startLocalService(root string, info endpointInfo, requestTimeout time.Duration) (*exec.Cmd, chan error, error) {
	venvPy := venvPythonPath(root)
	if !fileExists(venvPy) {
		return nil, nil, fmt.Errorf(
			"render service virtual environment is not set up (expected: %s)\n"+
				"  Run `make setup` (Windows) or run the bootstrap manually to install Python dependencies.",
			venvPy,
		)
	}

	outLogPath := filepath.Join(root, ".url2doc-render.out.log")
	errLogPath := filepath.Join(root, ".url2doc-render.err.log")
	outFile, err := os.Create(outLogPath)
	if err != nil {
		return nil, nil, fmt.Errorf("create render stdout log: %w", err)
	}
	errFile, err := os.Create(errLogPath)
	if err != nil {
		_ = outFile.Close()
		return nil, nil, fmt.Errorf("create render stderr log: %w", err)
	}

	cmd := exec.Command(
		venvPy,
		"-m", "uvicorn",
		"render_service.app:app",
		"--app-dir", filepath.Join(root, "python"),
		"--host", info.Host,
		"--port", info.Port,
	)
	cmd.Dir = root
	cmd.Stdout = outFile
	cmd.Stderr = errFile
	cmd.Env = withDefaultRenderEnv(os.Environ(), info.Host, info.Port, requestTimeout)

	if err := cmd.Start(); err != nil {
		_ = outFile.Close()
		_ = errFile.Close()
		return nil, nil, fmt.Errorf("start render service: %w", err)
	}

	done := make(chan error, 1)
	go func() {
		waitErr := cmd.Wait()
		_ = outFile.Close()
		_ = errFile.Close()
		done <- waitErr
		close(done)
	}()
	return cmd, done, nil
}

func withDefaultRenderEnv(base []string, host, port string, requestTimeout time.Duration) []string {
	envMap := make(map[string]string, len(base)+4)
	for _, kv := range base {
		if kv == "" {
			continue
		}
		parts := strings.SplitN(kv, "=", 2)
		key := parts[0]
		val := ""
		if len(parts) == 2 {
			val = parts[1]
		}
		envMap[key] = val
	}

	if strings.TrimSpace(envMap["URL2DOC_RENDER_BACKEND"]) == "" {
		envMap["URL2DOC_RENDER_BACKEND"] = "camoufox"
	}
	envMap["URL2DOC_RENDER_HOST"] = host
	envMap["URL2DOC_RENDER_PORT"] = port
	// Pass 80% of Go-side timeout to Python so browser always has headroom before Go cancels
	if strings.TrimSpace(envMap["URL2DOC_RENDER_TIMEOUT_MS"]) == "" && requestTimeout > 0 {
		envMap["URL2DOC_RENDER_TIMEOUT_MS"] = fmt.Sprintf("%d", (requestTimeout.Milliseconds()*8)/10)
	}

	out := make([]string, 0, len(envMap))
	for k, v := range envMap {
		out = append(out, k+"="+v)
	}
	return out
}

func stopProcess(cmd *exec.Cmd, done <-chan error, wait time.Duration) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
		return
	}

	_ = cmd.Process.Signal(os.Interrupt)
	select {
	case <-done:
		return
	case <-time.After(wait):
	}

	_ = cmd.Process.Kill()
	select {
	case <-done:
	case <-time.After(wait):
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
