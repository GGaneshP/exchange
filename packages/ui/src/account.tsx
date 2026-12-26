"use client";
import { useState, useEffect, useRef, FormEvent } from "react";
import { ShieldCheck, Eye, EyeOff } from "lucide-react";
const root =
  (process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080") + "/api/v1/";
type Data = Record<string, any>;
let refreshing: Promise<Data> | undefined;
async function api(
  path: string,
  method = "GET",
  body?: Data,
  retry = true,
): Promise<Data> {
  const res = await fetch(root + path, {
    method,
    credentials: "include",
    cache: "no-store",
    headers: { "X-Qbit": "1", "Content-Type": "application/json" },
    body: body && JSON.stringify(body),
  });
  if (res.status === 401 && retry) {
    refreshing ??= api("auth/refresh", "POST", {}, false).finally(() => {
      refreshing = undefined;
    });
    await refreshing;
    return api(path, method, body, false);
  }
  const data = await res.json();
  if (!res.ok) throw Error(data.error || "unavailable");
  return data;
}
const titles: Record<string, string> = {
  login: "Welcome back",
  register: "Create your account",
  verify: "Verify your email",
  forgot: "Forgot password?",
  reset: "Choose a new password",
  callback: "Continue with Google",
  admin: "Administrator access",
  restricted: "Account restricted",
  profile: "Your profile",
  security: "Account security",
  sessions: "Your devices",
  kyc: "KYC sandbox",
  customers: "Customer management",
  audit: "Audit history",
};
function Input({
  name,
  label,
  type = "text",
  value,
  optional = false,
}: {
  name: string;
  label: string;
  type?: string;
  value?: string;
  optional?: boolean;
}) {
  const [show, toggle] = useState(false);
  return (
    <label>
      {label}
      <span className="entry">
        <input
          name={name}
          type={show ? "text" : type}
          required={!optional}
          defaultValue={value}
          maxLength={name === "country" ? 2 : 254}
          pattern={name === "country" ? "[A-Za-z]{2}" : undefined}
          autoComplete={
            type === "password"
              ? name === "confirm"
                ? "new-password"
                : "off"
              : name === "email"
                ? "email"
                : "off"
          }
        />
        {type === "password" && (
          <button
            aria-label={show ? "Hide password" : "Show password"}
            type="button"
            onClick={() => toggle(!show)}
          >
            {show ? <EyeOff size={18} /> : <Eye size={18} />}
          </button>
        )}
      </span>
    </label>
  );
}
const messages: Record<string, string> = {
  authentication_failed:
    "Sign-in failed. Check your details and email verification.",
  access_denied: "Access denied. Check your account status.",
  expired_or_used_link:
    "This link has expired or was already used. Request another link or sign in.",
  invalid_request: "Check your details and try again.",
  invalid_picture: "Use a small PNG or JPEG up to 512 × 512 pixels.",
  rate_limited: "Too many attempts. Wait a minute and try again.",
  auth_unconfigured: "Authentication is unavailable in this environment.",
};
export function Access({ kind }: { kind: string }) {
  const [busy, setBusy] = useState(false),
    [note, setNote] = useState(""),
    [factor, setFactor] = useState<Data>(),
    [cool, wait] = useState(0),
    [link, setLink] = useState<Data>({});
  const reg = kind === "register",
    login = kind === "login",
    admin = kind === "admin",
    reset = kind === "reset",
    verify = kind === "verify";
  useEffect(() => {
    const args = new URLSearchParams(location.hash.slice(1) || location.search);
    setLink(Object.fromEntries(args));
    if (location.hash || kind === "callback")
      history.replaceState(null, "", location.pathname);
  }, [kind]);
  useEffect(() => {
    if (cool) {
      const id = setTimeout(() => wait(cool - 1), 1000);
      return () => clearTimeout(id);
    }
  }, [cool]);
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const p: Data = Object.fromEntries(new FormData(e.currentTarget));
    const action = factor
      ? "mfa"
      : verify && !link.token_hash
        ? "resend"
        : admin
          ? "login"
          : kind;
    if (
      (reg || reset) &&
      (p.password !== p.confirm ||
        !/^(?=.*[A-Z])(?=.*[a-z])(?=.*\d)(?=.*[^a-zA-Z0-9]).{12,72}$/.test(
          p.password,
        ))
    ) {
      setNote("Use matching passwords that meet all requirements.");
      return;
    }
    setBusy(true);
    setNote("");
    try {
      const data = await api(
        "auth/" + action,
        "POST",
        {
          ...p,
          ...factor,
          admin,
          terms: !!p.terms,
          privacy: !!p.privacy,
          remember: !!p.remember,
          country: p.country?.toUpperCase(),
          token_hash: link.token_hash,
          type: link.type,
          state: link.state,
          code: factor ? p.code : link.code,
        },
        false,
      );
      if (data.challenge) {
        setFactor(data);
        return;
      }
      if (reg) {
        location.assign("/verify-email");
        return;
      }
      if (data.accepted) {
        wait(60);
        setNote("If eligible, you’ll receive a secure link by email.");
        return;
      }
      if (data.pending) {
        setNote("Confirm the change in both inboxes.");
        return;
      }
      if (reset) {
        location.assign("/login");
        return;
      }
      if (verify) setNote("Email verified. Opening your profile…");
      setTimeout(
        () => location.assign(admin ? "/customers" : "/profile"),
        verify ? 1100 : 0,
      );
    } catch (err) {
      setNote(
        messages[(err as Error).message] ||
          "Unable to continue. Please try again.",
      );
      if (verify) setLink({});
    } finally {
      setBusy(false);
    }
  }
  return (
    <main className="account-shell">
      <section className="panel account">
        <small>
          <ShieldCheck size={17} /> QBIT / {admin ? "ADMIN" : "SANDBOX"}
        </small>
        <h1>{factor ? "Authenticator check" : titles[kind]}</h1>
        <p className="muted">
          {reg
            ? "One account for your virtual portfolio."
            : verify
              ? link.token_hash
                ? "Confirm this address to continue."
                : "Open the link in your inbox. Already verified? Sign in below."
              : kind === "restricted"
                ? "Access is limited. Contact your account administrator."
                : admin
                  ? "Authorized staff only. An enrolled authenticator is required."
                  : kind === "forgot"
                    ? "We’ll send a single-use link if the account is eligible."
                    : "Secure access to Qbit Exchange."}
        </p>
        {kind !== "restricted" && (
          <form onSubmit={submit} aria-busy={busy}>
            {factor ? (
              <Input label="Authenticator code" name="code" />
            ) : (
              <>
                {reg && (
                  <>
                    <Input label="Full name" name="name" />
                    <input
                      hidden
                      tabIndex={-1}
                      autoComplete="off"
                      name="website"
                    />
                  </>
                )}
                {(reg ||
                  login ||
                  admin ||
                  kind === "forgot" ||
                  (verify && !link.token_hash)) && (
                  <Input label="Email address" name="email" type="email" />
                )}
                {(reg || login || admin || reset) && (
                  <Input label="Password" name="password" type="password" />
                )}
                {(reg || reset) && (
                  <>
                    <span className="muted">
                      12–72 characters with upper and lower case, a number and a
                      symbol.
                    </span>
                    <Input
                      label="Confirm password"
                      name="confirm"
                      type="password"
                    />
                  </>
                )}
                {reg && (
                  <>
                    <div className="pair">
                      <Input label="Country (IN, US…)" name="country" />
                      <Input
                        label="Referral (optional)"
                        name="referral"
                        optional
                      />
                    </div>
                    <label>
                      <input required type="checkbox" name="terms" /> I accept
                      the{" "}
                      <a href="/terms" target="_blank" rel="noopener">
                        terms and conditions
                      </a>
                    </label>
                    <label>
                      <input required type="checkbox" name="privacy" /> I accept
                      the{" "}
                      <a href="/privacy" target="_blank" rel="noopener">
                        privacy policy
                      </a>
                    </label>
                  </>
                )}
                {login && (
                  <div className="pair">
                    <label>
                      <input type="checkbox" name="remember" /> Remember me
                    </label>
                    <a href="/forgot-password">Forgot password?</a>
                  </div>
                )}
              </>
            )}
            <button disabled={busy || !!cool}>
              {busy
                ? "Please wait…"
                : cool
                  ? "Retry in " + cool + "s"
                  : factor
                    ? "Verify authenticator"
                    : verify
                      ? link.token_hash
                        ? "Confirm email"
                        : "Resend verification link"
                      : reg
                        ? "Create account"
                        : reset
                          ? "Reset password"
                          : kind === "forgot"
                            ? "Send reset link"
                            : kind === "callback"
                              ? "Finish Google sign-in"
                              : "Sign in"}
            </button>
            {(reg || login) && (
              <button
                className="secondary"
                type="button"
                disabled={busy}
                onClick={async () => {
                  setBusy(true);
                  try {
                    location.assign(
                      (await api("auth/google", "POST", {}, false)).url,
                    );
                  } catch {
                    setNote("Google sign-in unavailable.");
                    setBusy(false);
                  }
                }}
              >
                Continue with Google
              </button>
            )}
          </form>
        )}
        <div role="status">{note}</div>
        {!admin && (
          <a href={login ? "/register" : "/login"}>
            {login ? "Create an account" : "Back to sign in"}
          </a>
        )}
        {login && (
          <>
            {" "}
            · <a href="/verify-email">Verify email</a>
          </>
        )}
      </section>
    </main>
  );
}
const paths: Record<string, string> = {
  profile: "profile",
  security: "profile/settings",
  sessions: "security/sessions",
  kyc: "kyc/status",
  customers: "admin/users",
  audit: "admin/audit-logs",
};
export function Account({ kind }: { kind: string }) {
  const [data, update] = useState<Data>(),
    [extra, setExtra] = useState<Data>({}),
    [note, message] = useState(""),
    [busy, lock] = useState(false);
  const file = useRef<HTMLInputElement>(null);
  const admin = kind === "customers" || kind === "audit";
  async function load() {
    const result = await api(paths[kind]);
    const more =
      kind === "sessions"
        ? "security/login-history"
        : kind === "profile"
          ? "wallet/provisioning-status"
          : admin
            ? "auth/me"
            : "";
    if (more) setExtra(await api(more));
    update(result);
  }
  useEffect(() => {
    load().catch((e) => {
      if (["authentication_failed", "sign_in_required"].includes(e.message))
        location.replace("/login");
      else if (e.message === "access_denied" && !admin)
        location.replace("/restricted");
      else message("Account unavailable. Please sign in again.");
    });
  }, [kind]);
  async function save(path: string, method = "POST", p: Data = {}) {
    lock(true);
    message("");
    try {
      await api(path, method, p);
      if (path.startsWith("auth/logout")) {
        location.replace("/login");
        return;
      }
      await load();
      message(
        path === "auth/email"
          ? "Check both email addresses to confirm."
          : "Saved successfully.",
      );
    } catch (e) {
      message(
        messages[(e as Error).message] || "Could not complete this action.",
      );
    } finally {
      lock(false);
    }
  }
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget,
      p: Data = Object.fromEntries(new FormData(form));
    if (p.email) {
      form.reset();
      return save("auth/email", "POST", p);
    }
    if (kind === "security") {
      p.product_emails = !!p.product_emails;
      if (p.theme === "system") delete document.documentElement.dataset.theme;
      else document.documentElement.dataset.theme = p.theme;
    }
    if (kind === "profile") {
      p.terms = p.privacy = !!p.agree;
      delete p.agree;
      p.country = p.country.toUpperCase();
      const img = file.current?.files?.[0];
      if (img) {
        if (img.size > 524288) {
          message("Choose an image under 512 KB.");
          return;
        }
        const bytes = new Uint8Array(await img.arrayBuffer());
        let value = "";
        for (const b of bytes) value += String.fromCharCode(b);
        p.avatar = btoa(value);
      }
    }
    return save(paths[kind], "PATCH", p);
  }
  return (
    <main className="account-shell">
      <section className="panel account wide">
        <nav>
          {(admin
            ? ["customers", "audit"]
            : ["profile", "security", "sessions", "kyc"]
          ).map((k) => (
            <a key={k} href={"/" + k}>
              {titles[k]}
            </a>
          ))}
        </nav>
        <h1>{titles[kind]}</h1>
        <div role="status">{note || (!data ? "Loading…" : "")}</div>
        {data && (
          <fieldset disabled={busy}>
            {kind === "profile" && (
              <>
                <p>
                  {data.email} · Verified · {data.status}
                </p>
                <p>
                  ID {data.user_id}
                  <br />
                  Joined {data.created_at} · KYC {data.kyc}
                  <br />
                  Last login {data.last_login}
                </p>
                {extra.provisioned && (
                  <strong>₹100,000 demo only · No withdrawals</strong>
                )}
                <form onSubmit={submit}>
                  {data.avatar && (
                    <img width="64" alt="Profile" src={data.avatar} />
                  )}
                  <label>
                    Profile image · PNG or JPEG, up to 512 × 512
                    <input
                      type="file"
                      accept="image/png,image/jpeg"
                      ref={file}
                    />
                  </label>
                  <Input
                    name="name"
                    label="Full name"
                    value={data.display_name}
                  />
                  <Input
                    name="country"
                    label="Country code"
                    value={data.country}
                  />
                  <Input
                    name="timezone"
                    label="Timezone"
                    value={data.timezone}
                  />
                  {!data.accepted_at && (
                    <label>
                      <input type="checkbox" required name="agree" /> Accept
                      terms and privacy policy
                    </label>
                  )}
                  <button>Save profile</button>
                </form>
              </>
            )}
            {kind === "security" && (
              <>
                <form onSubmit={submit}>
                  <label>
                    Theme
                    <select name="theme" defaultValue={data.theme}>
                      <option>system</option>
                      <option>dark</option>
                      <option>light</option>
                    </select>
                  </label>
                  <label>
                    Currency
                    <select name="currency" defaultValue={data.currency}>
                      <option>INR</option>
                      <option>USD</option>
                      <option>EUR</option>
                    </select>
                  </label>
                  <label>
                    <input
                      type="checkbox"
                      name="product_emails"
                      defaultChecked={data.product_emails}
                    />{" "}
                    Product emails
                  </label>
                  <button>Save preferences</button>
                </form>
                <h2>Change email</h2>
                <form onSubmit={submit}>
                  <Input type="email" name="email" label="New address" />
                  <Input
                    type="password"
                    name="password"
                    label="Current password"
                  />
                  <button>Request change</button>
                </form>
                <a href="/forgot-password">Reset password</a>
              </>
            )}
            {kind === "kyc" && (
              <>
                <p>
                  Synthetic documents only. Never send real identity details.
                </p>
                <p>
                  Identity and address · {data.status} {data.reason}
                </p>
                {["not_submitted", "rejected"].includes(data.status) &&
                  ["demo-pass", "demo-review"].map((fixture) => (
                    <button
                      key={fixture}
                      onClick={() => save("kyc/sandbox", "POST", { fixture })}
                    >
                      Submit {fixture}
                    </button>
                  ))}
              </>
            )}
            {data.items?.map((row: Data) => {
              const base = "admin/users/" + row.id;
              const can = (perm: string) => extra.permissions?.includes(perm);
              return (
                <article key={row.id}>
                  {kind === "sessions" ? (
                    <>
                      {row.device} · {row.created_at} · Expires {row.expires_at}{" "}
                      {row.current ? (
                        "This device"
                      ) : (
                        <button
                          onClick={() =>
                            save("security/sessions/" + row.id, "DELETE")
                          }
                        >
                          Revoke
                        </button>
                      )}
                    </>
                  ) : kind === "audit" ? (
                    <>
                      {row.created_at} · {row.actor_id} · {row.action} ·{" "}
                      {row.resource_id}
                    </>
                  ) : (
                    <>
                      <strong>
                        {row.display_name} · {row.status}
                      </strong>
                      <p>
                        {row.id} · KYC {row.kyc} {row.fixture}
                      </p>
                      {can("users.status") &&
                        ["active", "suspended", "restricted"].map((status) => (
                          <button
                            key={status}
                            onClick={() =>
                              save(base + "/status", "PATCH", { status })
                            }
                          >
                            {status}
                          </button>
                        ))}
                      {can("sessions.revoke") && (
                        <button onClick={() => save(base + "/revoke")}>
                          Revoke sessions
                        </button>
                      )}
                      {row.kyc === "submitted" &&
                        can("kyc.review") &&
                        ["approved", "incomplete", "mismatch"].map((reason) => (
                          <button
                            key={reason}
                            onClick={() =>
                              save(base + "/kyc", "PATCH", {
                                status:
                                  reason === "approved" ? reason : "rejected",
                                reason,
                              })
                            }
                          >
                            {reason === "approved"
                              ? "Approve"
                              : "Reject · " + reason}
                          </button>
                        ))}
                    </>
                  )}
                </article>
              );
            })}
            {kind === "sessions" && (
              <>
                <button onClick={() => save("auth/logout-all")}>
                  Sign out everywhere
                </button>
                <h2>Login history</h2>
                {extra.items?.map((item: Data, i: number) => (
                  <p key={i}>
                    {item.created_at} · {item.kind} {item.detail}
                  </p>
                ))}
              </>
            )}
            <button className="secondary" onClick={() => save("auth/logout")}>
              Sign out
            </button>
          </fieldset>
        )}
      </section>
    </main>
  );
}
