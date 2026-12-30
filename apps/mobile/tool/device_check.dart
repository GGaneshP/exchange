// CI-only entry point for a fresh emulator. No login or network required.
import 'dart:convert';
import 'package:app_links/app_links.dart';
import 'package:flutter/widgets.dart';
import 'package:qbit_mobile/accounts.dart';
import 'package:qbit_mobile/main.dart';
import 'package:supabase_flutter/supabase_flutter.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  if (configured || linkHost != 'accounts.example.invalid') {
    throw StateError('Device check requires an unconfigured sandbox');
  }
  const vault = Vault();
  final links = AppLinks();
  final initial = await links.getInitialLink();
  if (initial == null) {
    if (await vault.hasAccessToken()) {
      throw StateError('Expected clean storage');
    }
    final expiry = DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600;
    final payload = base64Url
        .encode(utf8.encode(jsonEncode({'exp': expiry})))
        .replaceAll('=', '');
    await vault.persistSession(jsonEncode({
      'access_token': 'e30.$payload.fixture',
      'token_type': 'bearer',
      'user': {
        'id': 'fixture',
        'aud': 'authenticated',
        'created_at': '2026-01-01T00:00:00Z',
        'app_metadata': {}
      }
    }));
    await vault.setItem(key: 'pkce', value: 'fixture');
    debugPrint('QBIT_CHECK saved');
  } else {
    if (!validAccountLink(initial) || initial.path != '/auth/callback') {
      throw StateError('Invalid cold launch');
    }
    final client = GoTrueClient(
        url: 'https://auth.example.invalid', autoRefreshToken: false);
    await client.recoverSession((await vault.accessToken())!);
    if (client.currentUser?.id != 'fixture' ||
        await vault.getItem(key: 'pkce') != 'fixture') {
      throw StateError('Recovery failed');
    }
    client.dispose();
    await vault.removePersistedSession();
    await vault.removeItem(key: 'pkce');
    if (await vault.hasAccessToken() ||
        await vault.getItem(key: 'pkce') != null) {
      throw StateError('Cleanup failed');
    }
    links.uriLinkStream.listen((uri) {
      if (validAccountLink(uri) && uri.path == '/verify-email') {
        debugPrint('QBIT_CHECK warm');
      }
    });
    debugPrint('QBIT_CHECK restored');
  }
  runApp(const QbitApp());
}
