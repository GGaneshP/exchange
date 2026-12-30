import 'dart:convert';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:qbit_mobile/accounts.dart';
import 'package:supabase_flutter/supabase_flutter.dart';
import 'restoration_test.dart' show fixture;

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  test(
      'Account sandbox registration, login, RPC authorization, recovery and Google PKCE',
      () async {
    FlutterSecureStorage.setMockInitialValues({});
    sandboxOrigin = 'https://preview.example.invalid';
    final ops = <String>[];
    final session = jsonDecode(fixture(3600));
    var deny = false;
    final client = MockClient((req) async {
      expect(req.url.host, 'example.invalid');
      final body = req.body.isEmpty ? {} : jsonDecode(req.body);
      http.Response ok(dynamic value) => http.Response(jsonEncode(value), 200,
          request: req, headers: {'content-type': 'application/json'});
      switch (req.url.path) {
        case '/auth/v1/signup':
          expect(body['data']['terms'], true);
          return ok(session['user']);
        case '/auth/v1/token':
          if (req.url.queryParameters['grant_type'] == 'pkce') {
            expect(body['code_verifier'], isNotEmpty);
            expect(body['auth_code'], 'fixture-code');
          } else {
            expect(req.url.queryParameters['grant_type'], 'password');
          }
          return ok(session);
        case '/auth/v1/recover':
          expect(body['email'], 'sandbox@example.invalid');
          return ok({});
        case '/rest/v1/rpc/qbit_account':
          expect(req.headers['Authorization'],
              'Bearer ${session['access_token']}');
          expect(body['payload']['device'], 'Android · Qbit Accounts');
          ops.add(body['op']);
          if (deny) {
            return http.Response('{"code":"42501","message":"denied"}', 403,
                request: req, headers: {'content-type': 'application/json'});
          }
          return ok({'status': 'active'});
        default:
          throw StateError('Unexpected route');
      }
    });
    await Supabase.initialize(
        url: 'https://example.invalid',
        publishableKey: 'fixture',
        httpClient: client,
        debug: false,
        authOptions: const FlutterAuthClientOptions(
            localStorage: Vault(),
            pkceAsyncStorage: Vault(),
            authFlowType: AuthFlowType.pkce,
            detectSessionInUri: false,
            autoRefreshToken: false));
    addTearDown(() async {
      sandboxOrigin = null;
      await Supabase.instance.dispose();
    });
    const email = 'sandbox@example.invalid';
    await auth
        .signUp(email: email, password: 'test fixture', data: {'terms': true});
    expect(auth.currentSession, isNull);
    await expectLater(request('profile'), throwsStateError);
    await auth.resetPasswordForEmail(email);
    await auth.signInWithPassword(email: email, password: 'test fixture');
    expect((await request('profile'))['status'], 'active');
    await request('profile/settings');
    await request('kyc/status');
    await request('profile', 'PATCH', {'name': 'Fixture'});
    await request('profile/settings', 'PATCH', {'product_emails': false});
    await request('kyc/sandbox', 'POST', {'fixture': 'demo-pass'});
    await expectLater(request('admin/users'), throwsStateError);
    expect(ops, [
      'profile',
      'settings',
      'kyc',
      'profile.update',
      'settings.update',
      'submit'
    ]);
    final url = await auth.getOAuthSignInUrl(
        provider: OAuthProvider.google,
        redirectTo: '$sandboxOrigin/auth/callback');
    expect(Uri.parse(url.url).queryParameters['code_challenge'], isNotEmpty);
    await auth.exchangeCodeForSession('fixture-code');
    await request('auth/logout', 'POST', {});
    expect(ops.last, 'logout');
    deny = true;
    await expectLater(request('profile'), throwsA(isA<PostgrestException>()));
  });
}
