import { NextResponse, type NextRequest } from "next/server";
export function proxy(request: NextRequest) {
  if (
    request.nextUrl.pathname === "/login" ||
    request.cookies.has("__Host-qbit-access")
  )
    return NextResponse.next();
  return NextResponse.redirect(new URL("/login?status=locked", request.url));
}
export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico|robots.txt).*)"],
};
