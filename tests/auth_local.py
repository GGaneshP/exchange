"""Disposable Auth and local SMTP integration, invoked only by scripts/test_auth_local.sh."""

import base64
import hmac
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


def mail():
    time.sleep(1)
    messages = call("http://qbit-mail:8025/api/v1/messages")[1]["messages"]
    msg = call("http://qbit-mail:8025/api/v1/message/" + messages[0]["ID"])[1]
    t = re.search(r'token=([^&"]+)', msg["HTML"])
    check(bool(t), "Email link")
    return t[1]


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
check(call(login, account)[0] == 200, "Password login")
check(call(login, {**account, "password": "wrong"})[0] >= 400, "Wrong password denied")
check(
    call("signup", account)[0] in (200, 400, 422, 429), "Repeat registration response"
)
time.sleep(2)
check(call("recover", {"email": account["email"]})[0] == 200, "Recovery request")
link = {"type": "recovery", "token_hash": mail()}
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
