import asyncio
import importlib.util
import os
import re
from contextlib import asynccontextmanager
from functools import lru_cache
from html import unescape

import httpx
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field


def _env_bool(name: str, default: bool) -> bool:
    raw = os.getenv(name)
    if raw is None:
        return default
    return raw.strip().lower() in {"1", "true", "yes", "on"}


_concurrency = int(os.getenv("URL2DOC_RENDER_CONCURRENCY", "2"))
_default_timeout_ms = int(os.getenv("URL2DOC_RENDER_TIMEOUT_MS", "25000"))
_backend_mode = os.getenv("URL2DOC_RENDER_BACKEND", "auto").strip().lower()
_browser_headless = _env_bool("URL2DOC_BROWSER_HEADLESS", True)
_camoufox_executable_env = os.getenv("URL2DOC_CAMOUFOX_EXECUTABLE_PATH", "").strip()
_semaphore = asyncio.Semaphore(_concurrency)

_title_re = re.compile(r"<title[^>]*>(.*?)</title>", re.IGNORECASE | re.DOTALL)

# Singleton browser instances (initialized in lifespan)
_camoufox_browser = None
_playwright_instance = None
_playwright_browser = None


class RenderRequest(BaseModel):
    url: str
    wait_ms: int = Field(default=1500, ge=0, le=120000)
    scroll: bool = False
    user_agent_profile: str | None = None


class RenderResponse(BaseModel):
    request_url: str
    final_url: str
    status: int
    content_type: str
    title: str
    html: str


class BackendUnavailableError(RuntimeError):
    pass


def _extract_title(html: str) -> str:
    match = _title_re.search(html)
    if not match:
        return ""
    return unescape(match.group(1)).strip()


def _playwright_available() -> bool:
    return importlib.util.find_spec("playwright.async_api") is not None


@lru_cache(maxsize=1)
def _load_camoufox_module():
    try:
        import camoufox  # type: ignore
    except Exception:
        return None
    return camoufox


def _camoufox_available() -> bool:
    return _load_camoufox_module() is not None


def _resolve_camoufox_executable() -> str | None:
    if _camoufox_executable_env:
        return _camoufox_executable_env

    camoufox = _load_camoufox_module()
    if camoufox is None:
        return None

    for attr_name in ("executable_path", "binary_path", "browser_path", "BROWSER_PATH"):
        candidate = getattr(camoufox, attr_name, None)
        if callable(candidate):
            try:
                candidate = candidate()
            except Exception:
                continue
        if isinstance(candidate, str) and candidate.strip():
            return candidate.strip()
    return None


def _resolve_backend() -> tuple[str, str | None]:
    mode = _backend_mode
    if mode not in {"auto", "httpx", "playwright", "camoufox"}:
        raise BackendUnavailableError(
            f"invalid URL2DOC_RENDER_BACKEND={mode}; expected auto|httpx|playwright|camoufox"
        )

    playwright_ok = _playwright_available()
    camoufox_ok = _camoufox_available()
    camoufox_exec = _resolve_camoufox_executable()

    if mode == "httpx":
        return "httpx", None
    if mode == "playwright":
        if not playwright_ok:
            raise BackendUnavailableError("playwright backend selected but playwright is not installed")
        return "playwright", None
    if mode == "camoufox":
        if not playwright_ok:
            raise BackendUnavailableError("camoufox backend selected but playwright is not installed")
        if not camoufox_ok and not camoufox_exec:
            raise BackendUnavailableError(
                "camoufox backend selected but camoufox package is unavailable and executable path is not resolved; "
                "install camoufox or set URL2DOC_CAMOUFOX_EXECUTABLE_PATH"
            )
        return "camoufox", camoufox_exec

    if playwright_ok and (camoufox_ok or camoufox_exec):
        return "camoufox", camoufox_exec
    if playwright_ok:
        return "playwright", None
    return "httpx", None


def _backend_candidates() -> list[tuple[str, str | None]]:
    mode = _backend_mode
    if mode != "auto":
        backend, executable = _resolve_backend()
        return [(backend, executable)]

    playwright_ok = _playwright_available()
    camoufox_ok = _camoufox_available()
    camoufox_exec = _resolve_camoufox_executable()
    candidates: list[tuple[str, str | None]] = []
    if playwright_ok and (camoufox_ok or camoufox_exec):
        candidates.append(("camoufox", camoufox_exec))
    if playwright_ok:
        candidates.append(("playwright", None))
    candidates.append(("httpx", None))
    return candidates


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Start singleton browser on service startup, shut it down on exit."""
    global _camoufox_browser, _playwright_instance, _playwright_browser

    try:
        candidates = _backend_candidates()
    except BackendUnavailableError:
        candidates = [("httpx", None)]

    for backend, executable_path in candidates:
        if backend == "camoufox":
            camoufox_mod = _load_camoufox_module()
            if camoufox_mod is not None:
                try:
                    launch_kwargs: dict = {"headless": _browser_headless}
                    if executable_path:
                        launch_kwargs["executable_path"] = executable_path
                    _camoufox_browser = await camoufox_mod.AsyncCamoufox(**launch_kwargs).__aenter__()
                    break
                except Exception:
                    _camoufox_browser = None
                    # fall through to next candidate
        elif backend == "playwright":
            try:
                from playwright.async_api import async_playwright
                _playwright_instance = await async_playwright().__aenter__()
                launch_kwargs = {"headless": _browser_headless}
                if executable_path:
                    launch_kwargs["executable_path"] = executable_path
                _playwright_browser = await _playwright_instance.firefox.launch(**launch_kwargs)
                break
            except Exception:
                _playwright_instance = None
                _playwright_browser = None
        else:
            # httpx needs no startup
            break

    yield

    # Shutdown
    if _playwright_browser is not None:
        try:
            await _playwright_browser.close()
        except Exception:
            pass
        _playwright_browser = None
    if _playwright_instance is not None:
        try:
            await _playwright_instance.__aexit__(None, None, None)
        except Exception:
            pass
        _playwright_instance = None
    if _camoufox_browser is not None:
        try:
            await _camoufox_browser.__aexit__(None, None, None)
        except Exception:
            pass
        _camoufox_browser = None


app = FastAPI(title="url2doc render service", version="0.1.0", lifespan=lifespan)


@app.get("/health")
async def health() -> dict[str, str | int | bool]:
    backend = "httpx"
    detail = ""
    try:
        backend, _ = _resolve_backend()
    except BackendUnavailableError as exc:
        backend = "unavailable"
        detail = str(exc)

    browser_ready = (
        _camoufox_browser is not None
        or _playwright_browser is not None
        or backend == "httpx"
    )

    return {
        "status": "ok",
        "mode": _backend_mode,
        "backend": backend,
        "concurrency": _concurrency,
        "browser_headless": _browser_headless,
        "browser_ready": browser_ready,
        "detail": detail,
    }


@app.post("/render", response_model=RenderResponse)
async def render(req: RenderRequest) -> RenderResponse:
    async with _semaphore:
        try:
            candidates = _backend_candidates()
        except BackendUnavailableError as exc:
            raise HTTPException(status_code=500, detail=str(exc)) from exc

        timeout_ms = _default_timeout_ms
        errors: list[str] = []
        for idx, (backend, executable_path) in enumerate(candidates):
            try:
                if backend == "httpx":
                    return await _render_httpx(req, timeout_ms)
                if backend == "camoufox":
                    return await _render_camoufox(req, timeout_ms, executable_path)
                return await _render_playwright(req, timeout_ms, backend, executable_path)
            except HTTPException as exc:
                errors.append(f"{backend}: {exc.detail}")
                is_last = idx == len(candidates) - 1
                if _backend_mode != "auto" or is_last:
                    if _backend_mode == "auto" and len(errors) > 1:
                        detail = "all backends failed: " + " | ".join(errors)
                        raise HTTPException(status_code=502, detail=detail) from exc
                    raise

        raise HTTPException(status_code=502, detail="render failed: no backend candidates")


async def _render_httpx(req: RenderRequest, timeout_ms: int) -> RenderResponse:
    timeout = httpx.Timeout(timeout_ms / 1000.0)
    try:
        async with httpx.AsyncClient(follow_redirects=True, timeout=timeout) as client:
            response = await client.get(req.url)
            if req.wait_ms > 0:
                await asyncio.sleep(req.wait_ms / 1000.0)
    except httpx.TimeoutException as exc:
        raise HTTPException(status_code=504, detail=f"render timeout: {exc}") from exc
    except httpx.HTTPError as exc:
        raise HTTPException(status_code=502, detail=f"render request failed: {exc}") from exc

    content_type = response.headers.get("content-type", "")
    html = response.text
    title = _extract_title(html)

    return RenderResponse(
        request_url=req.url,
        final_url=str(response.url),
        status=response.status_code,
        content_type=content_type,
        title=title,
        html=html,
    )


async def _render_playwright(
    req: RenderRequest, timeout_ms: int, backend: str, executable_path: str | None
) -> RenderResponse:
    try:
        from playwright.async_api import TimeoutError as PlaywrightTimeoutError
    except ImportError as exc:
        raise HTTPException(
            status_code=500,
            detail="browser backend requires playwright; install package and browser binaries",
        ) from exc

    # Use singleton browser if available
    browser = _playwright_browser
    owns_browser = False
    if browser is None:
        # Fallback: launch a temporary browser (singleton not ready)
        try:
            from playwright.async_api import async_playwright
            _tmp_pw = await async_playwright().__aenter__()
            launch_kwargs: dict = {"headless": _browser_headless}
            if executable_path:
                launch_kwargs["executable_path"] = executable_path
            browser = await _tmp_pw.firefox.launch(**launch_kwargs)
            owns_browser = True
        except Exception as exc:
            raise HTTPException(status_code=500, detail=f"failed to launch playwright browser: {exc}") from exc

    context = None
    try:
        context = await browser.new_context()
        page = await context.new_page()
        response = await page.goto(req.url, wait_until="domcontentloaded", timeout=timeout_ms)
        if req.scroll:
            await _scroll_page(page)
        if req.wait_ms > 0:
            await page.wait_for_timeout(req.wait_ms)
        return await _build_browser_response(req, page, response)
    except PlaywrightTimeoutError as exc:
        raise HTTPException(status_code=504, detail=f"render timeout ({backend}): {exc}") from exc
    except HTTPException:
        raise
    except Exception as exc:
        raise HTTPException(status_code=502, detail=f"render request failed ({backend}): {exc}") from exc
    finally:
        if context is not None:
            await context.close()
        if owns_browser:
            await browser.close()


async def _render_camoufox(
    req: RenderRequest, timeout_ms: int, executable_path: str | None
) -> RenderResponse:
    try:
        from playwright.async_api import TimeoutError as PlaywrightTimeoutError
    except ImportError as exc:
        raise HTTPException(
            status_code=500,
            detail="camoufox backend requires playwright; install package and browser binaries",
        ) from exc

    # Use singleton browser if available
    browser = _camoufox_browser
    if browser is None:
        # Singleton not ready — fall back to playwright singleton or httpx
        if _playwright_browser is not None:
            return await _render_playwright(req, timeout_ms, "playwright-fallback", executable_path)
        return await _render_httpx(req, timeout_ms)

    try:
        page = await browser.new_page()
        try:
            response = await page.goto(req.url, wait_until="domcontentloaded", timeout=timeout_ms)
            if req.scroll:
                await _scroll_page(page)
            if req.wait_ms > 0:
                await page.wait_for_timeout(req.wait_ms)
            return await _build_browser_response(req, page, response)
        finally:
            await page.close()
    except PlaywrightTimeoutError as exc:
        raise HTTPException(status_code=504, detail=f"render timeout (camoufox): {exc}") from exc
    except HTTPException:
        raise
    except Exception as exc:
        raise HTTPException(status_code=502, detail=f"render request failed (camoufox): {exc}") from exc


async def _build_browser_response(req: RenderRequest, page, response) -> RenderResponse:
    html = await page.content()
    title = (await page.title()).strip() or _extract_title(html)
    final_url = page.url
    status = response.status if response is not None else 200
    content_type = response.headers.get("content-type", "") if response is not None else ""

    return RenderResponse(
        request_url=req.url,
        final_url=final_url,
        status=status,
        content_type=content_type,
        title=title,
        html=html,
    )


async def _scroll_page(page) -> None:
    for _ in range(3):
        await page.evaluate(
            "window.scrollTo(0, Math.max(document.body.scrollHeight, document.documentElement.scrollHeight));"
        )
        await page.wait_for_timeout(250)
