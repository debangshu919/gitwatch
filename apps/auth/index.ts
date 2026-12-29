const addr = process.env.AUTH_ADDR ?? ":3001";
const port = Number(addr.includes(":") ? addr.split(":").pop() : addr) || 3001;

const server = Bun.serve({
  port,
  hostname: "0.0.0.0",
  fetch(req) {
    const url = new URL(req.url);
    if (url.pathname === "/healthz") {
      return Response.json({ status: "ok", service: "auth" });
    }
    if (url.pathname === "/readyz") {
      return Response.json({ status: "ready", service: "auth" });
    }
    return Response.json(
      { error: "auth service bootstrap only" },
      { status: 501 },
    );
  },
});

console.log(`auth bootstrap listening on ${server.hostname}:${server.port}`);
