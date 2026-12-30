import { NextRequest, NextResponse } from "next/server";

// Only the Android sandbox uses this state prefix. The application checks the
// original state in secure storage and exchanges the code with its PKCE verifier.
export function proxy(request: NextRequest) {
  const query = request.nextUrl.searchParams;
  const states = query.getAll("state");
  if (!states.some((s) => s.startsWith("android_"))) return NextResponse.next();
  const state = states[0];
  const code = query.get("code") ?? "";
  const valid =
    request.method === "GET" &&
    states.length === 1 &&
    query.getAll("code").length === 1 &&
    !query.has("error") &&
    !query.has("error_description") &&
    /^android_[A-Za-z0-9_-]{43}$/.test(state) &&
    /^[A-Za-z0-9_-]{16,256}$/.test(code);
  const panel = valid
    ? `<h1>Return to Qbit Accounts</h1>
       <p>Continue only if you started this sign-in on this Android phone.</p>
       <a href="intent://signin/auth/callback?state=${state}&amp;code=${code}#Intent;scheme=qbitaccounts;package=com.qbitexchange.qbit_mobile.accounts;end">Open Qbit Accounts</a>`
    : "<h1>Sign-in incomplete</h1><p>Start again from Qbit Accounts.</p>";
  return new NextResponse(`<!doctype html><html lang="en"><head>
    <meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
    <title>Qbit Accounts</title><style>
    body{background:#071317;color:white;font:17px/1.55 system-ui;margin:16vh auto;padding:24px;max-width:430px}
    a{background:#98f1c6;color:#081914;text-decoration:none;display:block;font-weight:bold;text-align:center;border-radius:14px;padding:16px}
    small{color:#98f1c6;letter-spacing:.15em}</style></head>
    <body><main><small>QBIT / SANDBOX</small>${panel}</main></body></html>`, {
    status: valid ? 200 : 400,
    headers: {
      "Content-Type": "text/html; charset=utf-8",
      "Cache-Control": "private, no-store",
      "Referrer-Policy": "no-referrer",
      "X-Content-Type-Options": "nosniff",
      "Content-Security-Policy": "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; form-action 'none'; base-uri 'none'",
    },
  });
}

export const config = { matcher: "/auth/callback" };
