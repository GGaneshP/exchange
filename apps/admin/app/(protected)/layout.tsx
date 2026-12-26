import { redirect } from "next/navigation";
// Server-enforced deny by default. Replace only with verified administrator
// session, strong MFA and server-side permission checks in a later phase.
export default function ProtectedLayout(){redirect("/login?status=locked")}
