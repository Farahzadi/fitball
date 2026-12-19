// Cloudflare Pages Function: proxies /api/* to the backend.
// Set BACKEND_URL (e.g. https://fitball-api.onrender.com) in the Pages project settings.
export async function onRequest({ request, env }) {
  if (!env.BACKEND_URL) {
    return new Response("BACKEND_URL is not configured", { status: 500 });
  }
  const url = new URL(request.url);
  const target = new URL(url.pathname + url.search, env.BACKEND_URL);
  return fetch(new Request(target, request));
}
