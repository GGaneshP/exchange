"""Consume a local security-event export inside the isolated Auth test network."""
from email.message import EmailMessage
from pathlib import Path
import json
import re
import smtplib
import sqlite3
import sys
from urllib.request import urlopen

TEMPLATES = {
    "welcome": "welcome",
    "password_changed": "password-changed",
    "new_device": "new-device",
    "security_alert": "security-alert",
    "status.suspended": "suspended",
}
INBOX = "events@example.invalid"


def deliver(events, db, client):
    db.execute("create table if not exists delivered(id integer primary key)")
    for event in events:
        template = TEMPLATES.get(event["kind"])
        if not template:
            continue
        with db:
            if not db.execute("insert or ignore into delivered values (?)", (event["id"],)).rowcount:
                continue
            body = Path("/templates", template + ".html").read_text().replace(
                "{{ .SiteURL }}", "http://localhost:3000")
            if "{{" in body or "QBIT EXCHANGE" not in body:
                raise ValueError("Invalid notification template")
            message = EmailMessage()
            message["Subject"] = re.search(r"<title>([^<]+)</title>", body)[1]
            message["From"] = "sandbox@example.invalid"
            message["To"] = INBOX
            message["Message-ID"] = f'<sandbox-{int(event["id"])}@example.invalid>'
            message.set_content(body, subtype="html")
            client.send_message(message)


if __name__ == "__main__":
    events = [json.loads(line) for line in sys.stdin]
    assert set(TEMPLATES).issubset({event["kind"] for event in events})
    expected = sum(event["kind"] in TEMPLATES for event in events)
    with sqlite3.connect(":memory:") as db, smtplib.SMTP("qbit-mail", 1025, timeout=8) as client:
        deliver(events, db, client)
        deliver(events, db, client)
    with urlopen("http://qbit-mail:8025/api/v1/messages?limit=100", timeout=8) as response:
        messages = json.load(response)["messages"]
    received = [m for m in messages if m["To"][0]["Address"] == INBOX]
    assert len(received) == expected
    assert len({m["Subject"] for m in received}) == len(TEMPLATES)
    print("Five branded security notifications and duplicate suppression PASS")
