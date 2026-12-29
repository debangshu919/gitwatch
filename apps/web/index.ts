const addr = process.env.WEB_ADDR ?? ":3000";
const port = Number(addr.includes(":") ? addr.split(":").pop() : addr) || 3000;

const server = Bun.serve({
  port,
  hostname: "0.0.0.0",
  fetch(req) {
    const url = new URL(req.url);
    if (url.pathname === "/healthz") {
      return Response.json({ status: "ok", service: "web" });
    }
    if (url.pathname === "/readyz") {
      return Response.json({ status: "ready", service: "web" });
    }
    return new Response("gitwatch web bootstrap", {
      headers: { "content-type": "text/plain; charset=utf-8" },
    });
  },
});

console.log(`web bootstrap listening on ${server.hostname}:${server.port}`);
