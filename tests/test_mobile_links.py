"""Check native link registration separately from signed device verification."""
import plistlib
import re
import unittest
import xml.etree.ElementTree as ET
from pathlib import Path

APP = Path(__file__).resolve().parents[1] / "apps/mobile"
A = "{http://schemas.android.com/apk/res/android}"
HOST = re.search(r"QBIT_LINK_HOST',\s*defaultValue: '([^']+)'",
                 (APP / "lib/accounts.dart").read_text()).group(1)


class NativeLinks(unittest.TestCase):
    def test_android(self):
        manifest = ET.parse(APP / "android/app/src/main/AndroidManifest.xml")
        app = manifest.find("application")
        self.assertEqual(app.get(A+"allowBackup"), "false")
        activity = app.find("activity")
        self.assertEqual(activity.find(f"meta-data[@{A}name='flutter_deeplinking_enabled']").get(A+"value"), "false")
        verified, = activity.findall(f"intent-filter[@{A}autoVerify='true']")
        self.assertEqual(verified.find("action").get(A+"name"), "android.intent.action.VIEW")
        self.assertEqual({c.get(A+"name") for c in verified.findall("category")},
                         {"android.intent.category.DEFAULT", "android.intent.category.BROWSABLE"})
        self.assertCountEqual([d.attrib for d in verified.findall("data")],
                              [{A+"scheme": "https", A+"host": HOST},
                               {A+"path": "/verify-email"}, {A+"path": "/reset-password"},
                               {A+"path": "/auth/callback"}])

    def test_ios(self):
        ios = APP / "ios"
        info = plistlib.loads((ios / "Runner/Info.plist").read_bytes())
        self.assertIs(info["FlutterDeepLinkingEnabled"], False)
        ent = plistlib.loads((ios / "Runner/Runner.entitlements").read_bytes())
        self.assertEqual(ent["com.apple.developer.associated-domains"], ["applinks:"+HOST])
        project = (ios / "Runner.xcodeproj/project.pbxproj").read_text()
        self.assertEqual(project.count("CODE_SIGN_ENTITLEMENTS = Runner/Runner.entitlements;"), 3)
