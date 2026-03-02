import asyncio
import os
import re
from html import unescape

import httpx
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

app = FastAPI(title="url2doc render service", version="0.1.0")

_concurrency = int(os.getenv("URL2DOC_RENDER_CONCURRENCY", "2"))
_default_timeout_ms = int(os.getenv("URL2DOC_RENDER_TIMEOUT_MS", "25000"))
_semaphore = asyncio.Semaphore(_concurrency)

_title_re = re.compile(r"<title[^>]*>(.*?)</title>", re.IGNORECASE | re.DOTALL)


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


def _extract_title(html: str) -> str:
    match = _title_re.search(html)
    if not match:
        return ""
    return unescape(match.group(1)).strip()


@app.get("/health")
async def health() -> dict[str, str | int]:
    return {"status": "ok", "backend": "stub-httpx", "concurrency": _concurrency}


@app.post("/render", response_model=RenderResponse)
async def render(req: RenderRequest) -> RenderResponse:
    timeout_ms = _default_timeout_ms
    timeout = httpx.Timeout(timeout_ms / 1000.0)

    async with _semaphore:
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
