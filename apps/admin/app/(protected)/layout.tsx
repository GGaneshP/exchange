import { cookies } from "next/headers";
import { redirect } from "next/navigation";
export default async function ProtectedLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const access = (await cookies()).get("__Host-qbit-access");
  if (!access) redirect("/login");
  const url =
    process.env.QBIT_INTERNAL_API_URL ||
    process.env.NEXT_PUBLIC_API_URL ||
    "http://localhost:8080";
  const me = await fetch(url + "/api/v1/auth/me", {
    cache: "no-store",
    headers: { Authorization: "Bearer " + access.value },
    redirect: "error",
  })
    .then((r) => (r.ok ? r.json() : null))
    .catch(() => null);
  if (!me?.admin || !me.permissions?.length) redirect("/login");
  return children;
}
