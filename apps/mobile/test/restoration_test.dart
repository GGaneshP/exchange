import 'dart:convert';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:qbit_mobile/accounts.dart';
import 'package:supabase_flutter/supabase_flutter.dart';

// Only SDK state transitions are tested. The mock never contacts a provider.
String fixture(int seconds) {
  String encode(Object data) =>
      base64Url.encode(utf8.encode(jsonEncode(data))).replaceAll('=', '');
  final exp = DateTime.now().millisecondsSinceEpoch ~/ 1000 + seconds;
  return jsonEncode({
    'access_token': '${encode({})}.${encode({'exp': exp})}.fixture',
    'token_type': 'bearer',
    'refresh_token': seconds < 0 ? 'old' : 'new',
    'user': {
      'id': 'example',
      'aud': 'authenticated',
      'created_at': '2026-01-01T00:00:00Z',
      'app_metadata': {}
    }
  });
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  const vault = Vault();
  for (final scenario in ['valid', 'expired', 'revoked']) {
    test('Restore $scenario session through Supabase SDK', () async {
      FlutterSecureStorage.setMockInitialValues({});
      await vault.persistSession(fixture(scenario == 'valid' ? 3600 : -3600));
      var calls = 0;
      final client = GoTrueClient(
          url: 'https://auth.example.invalid',
          httpClient: MockClient((r) async {
            calls++;
            expect(r.method, 'POST');
            expect(r.url.queryParameters['grant_type'], 'refresh_token');
            expect(jsonDecode(r.body)['refresh_token'], 'old');
            return http.Response(
                scenario == 'revoked'
                    ? '{"message":"invalid refresh token","error_code":"refresh_token_not_found"}'
                    : fixture(3600),
                scenario == 'revoked' ? 400 : 200,
                headers: {'content-type': 'application/json'});
          }));
      addTearDown(client.dispose);
      final recovery =
          client.recoverSession((await const Vault().accessToken())!);
      if (scenario == 'revoked') {
        await expectLater(recovery, throwsA(isA<AuthException>()));
        expect(client.currentSession, isNull);
      } else {
        await recovery;
        expect(client.currentSession!.user.id, 'example');
        expect(client.currentSession!.refreshToken, 'new');
        expect(client.currentSession!.isExpired, isFalse);
      }
      expect(calls, scenario == 'valid' ? 0 : 1);
    });
  }
}
