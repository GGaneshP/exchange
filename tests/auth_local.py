"""Disposable Auth and local SMTP integration, invoked only by scripts/test_auth_local.sh."""

import base64
import hmac
from html import unescape
from urllib.parse import urlsplit, parse_qs
import json
import re
import secrets
import struct
import sys
import time
import urllib.request as u


def call(path, data=None, token=None, method=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    try:
        req = u.Request(
            path if path.startswith("http:") else "http://qbit-gt:9999/" + path,
            headers=headers,
            data=json.dumps(data).encode() if data is not None else None,
            method=method,
        )
        with u.urlopen(req, timeout=6) as r:
            return r.status, json.loads(r.read() or b"{}")
    except u.HTTPError as e:
        return e.code, json.loads(e.read() or b"{}")


def check(result, action):
    print(action, "PASS" if result else "FAIL", flush=True)
    if not result:
        sys.exit(1)


def branded_link(body, kind):
    links = re.findall(r'href="([^"]+)"', body)
    check(len(links) == 1 and "QBIT EXCHANGE" in body, "Branded " + kind)
    url = urlsplit(unescape(links[0]))
    fields = parse_qs(url.fragment, keep_blank_values=True)
    path = "/reset-password" if kind == "recovery" else "/verify-email"
    check(
        url.scheme == "http" and url.netloc == "localhost:3000"
        and url.path == path and not url.query
        and set(fields) == {"type", "token_hash"} and fields["type"] == [kind]
        and len(fields["token_hash"]) == 1 and bool(fields["token_hash"][0]),
        "Single-purpose fragment " + kind,
    )
    return fields["token_hash"][0]


def mail(kind="signup"):
    time.sleep(1)
    messages = call("http://qbit-mail:8025/api/v1/messages")[1]["messages"]
    msg = call("http://qbit-mail:8025/api/v1/message/" + messages[0]["ID"])[1]
    return branded_link(msg["HTML"], kind)


account = {
    "email": secrets.token_hex(6) + "@example.invalid",
    "password": secrets.token_hex(18) + "Aa!3",
}
login = "token?grant_type=password"
check(
    call("signup", {**account, "data": {"full_name": "Synthetic", "country": "IN"}})[0]
    == 200,
    "Signup",
)
check(call(login, account)[0] in [400, 422], "Unverified denied")
link = {"type": "signup", "token_hash": mail()}
status, session = call("verify", link)
check(status == 200 and "access_token" in session, "Confirm")
check(call("verify", link)[0] >= 400, "Replay denied")


def rpc(token, op, payload=None):
    if payload is None:
        payload = {}
    status, obj = call(
        "http://rest:3000/rpc/qbit_account", {"op": op, "payload": payload}, token
    )
    if status != 200:
        print(op, status, obj.get("code", ""), flush=True)
    return status, obj


token = session["access_token"]
check(rpc(token, "me")[1].get("display_name") == "Synthetic", "Active account")
check(
    rpc(token, "profile.update", {"name": "Fixture"})[1].get("display_name")
    == "Fixture",
    "Profile",
)
check(
    rpc(token, "settings.update", {"currency": "USD"})[1].get("currency") == "USD",
    "Settings",
)
check(rpc(token, "submit", {"fixture": "demo-pass"})[0] == 200, "KYC")
check(rpc(token, "wallet")[1].get("illustrative_inr") == 100000, "Provisioning")
check(rpc(token, "directory")[0] == 403, "Admin isolation")
status, rotated = call(
    "token?grant_type=refresh_token", {"refresh_token": session["refresh_token"]}
)
check(
    status == 200 and rotated["refresh_token"] != session["refresh_token"],
    "Refresh rotated",
)
token = rotated["access_token"]
check(rpc(token, "me")[0] == 200, "Profile after refresh")
status, second = call(login, account)
check(status == 200 and rpc(second["access_token"], "me")[0] == 200, "Second device")
rows = rpc(token, "sessions")[1]["items"]
check(len(rows) == 2, "Two sessions")
target = next(row["id"] for row in rows if not row["current"])
check(rpc(token, "revoke", {"id": target})[0] == 200, "Revoke second device")
check(rpc(second["access_token"], "me")[0] == 403, "Second device blocked")
status, new = call(
    "token?grant_type=refresh_token", {"refresh_token": second["refresh_token"]}
)
check(
    status >= 400 or rpc(new["access_token"], "me")[0] == 403,
    "Revocation survives refresh",
)
check(rpc(token, "history")[0] == 200, "Owner retains history")
time.sleep(2)
dest = secrets.token_hex(6) + "@example.invalid"
check(call("user", {"email": dest}, token, "PUT")[0] == 200, "Email change initiated")
time.sleep(2)
messages = call("http://qbit-mail:8025/api/v1/messages")[1]["messages"][:2]
check(
    {m["To"][0]["Address"] for m in messages} == {account["email"], dest},
    "Both inboxes challenged",
)
for i, m in enumerate(messages):
    html = call("http://qbit-mail:8025/api/v1/message/" + m["ID"])[1]["HTML"]
    h = branded_link(html, "email_change")
    check(
        call("verify", {"type": "email_change", "token_hash": h})[0] == 200,
        "Confirm change",
    )
    check(
        call("user", token=token)[1]["email"] == [account["email"], dest][i],
        "Address gated by both links",
    )
account["email"] = dest
check(rpc(token, "profile")[1]["email"] == dest, "Updated profile")
check(rpc(token, "logout")[0] == 200, "Signout")
check(rpc(token, "me")[0] == 403, "Revocation")

check(call(login, account)[0] == 200, "Password login")
check(call(login, {**account, "password": "wrong"})[0] >= 400, "Wrong password denied")
check(
    call("signup", account)[0] in (200, 400, 422, 429), "Repeat registration response"
)
time.sleep(2)
check(call("recover", {"email": account["email"]})[0] == 200, "Recovery request")
link = {"type": "recovery", "token_hash": mail("recovery")}
status, session = call("verify", link)
check(status == 200, "Recovery link")
check(
    call(
        "user",
        {"password": secrets.token_hex(18) + "Aa!3"},
        session["access_token"],
        "PUT",
    )[0]
    == 200,
    "Password reset",
)
check(
    call("logout?scope=global", {}, session["access_token"])[0] in (200, 204),
    "Logout all",
)
check(call(login, account)[0] >= 400, "Old password denied")
check(call("verify", link)[0] >= 400, "Reset replay denied")
# Isolated authenticator enrollment exercise. No factor or code leaves this container.


user = {
    "email": secrets.token_hex(6) + "@example.invalid",
    "password": secrets.token_hex(18) + "Aa!3",
}
check(call("signup", user)[0] == 200, "Staff fixture")
status, session = call("verify", {"type": "signup", "token_hash": mail()})
check(status == 200, "Staff confirmation")
access = session["access_token"]
check(rpc(access, "directory")[0] == 403, "Staff without MFA denied")
status, factor = call(
    "factors", {"factor_type": "totp", "friendly_name": "Dev"}, access
)
check(status == 200, "TOTP enrollment")
path = "factors/" + factor["id"]
status, challenge = call(path + "/challenge", {}, access)
check(status == 200, "TOTP challenge")
secret = factor["totp"]["secret"]
key = base64.b32decode(secret + "=" * (-len(secret) % 8))
digest = hmac.digest(key, struct.pack(">Q", int(time.time()) // 30), "sha1")
start = digest[-1] & 15
code = (int.from_bytes(digest[start : start + 4], "big") & 0x7FFFFFFF) % 1000000
status, pair = call(
    path + "/verify", {"challenge_id": challenge["id"], "code": f"{code:06d}"}, access
)
check(status == 200 and "refresh_token" in pair, "Authenticator verification")

staff = pair["access_token"]
check(rpc(staff, "directory")[0] == 200, "Auditor access after MFA")
check(rpc(staff, "audit")[0] == 200, "Audit access")
check(
    rpc(staff, "status", {"id": session["user"]["id"], "status": "suspended"})[0]
    == 403,
    "Self-status denied",
)
check(
    call(
        "signup",
        {
            "email": secrets.token_hex(8) + "@example.invalid",
            "password": secrets.token_hex(14) + "Aa1!",
        },
    )[0]
    == 200,
    "Expired fixture",
)
old_confirm = {"type": "signup", "token_hash": mail()}
check(
    call("recover", {"email": account["email"]})[0] == 200, "Expired recovery fixture"
)
old_reset = {"type": "recovery", "token_hash": mail("recovery")}
time.sleep(12)
check(call("verify", old_confirm)[0] >= 400, "Expired signup rejected")
check(call("verify", old_reset)[0] >= 400, "Expired recovery rejected")
