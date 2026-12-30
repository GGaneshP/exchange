import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:qbit_mobile/accounts.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  test("Only an unambiguous Android PKCE return is accepted", () {
    final state = "android_${"a" * 43}";
    final link =
        "qbitaccounts://signin/auth/callback?state=$state&code=abcdefghijklmnop";
    expect(validRelay(Uri.parse(link)), isTrue);
    for (final bad in [
      "$link&state=$state",
      "$link&code=extra",
      "$link#token",
      link.replaceFirst("signin", "other"),
      link.replaceFirst(state, "bad")
    ]) {
      expect(validRelay(Uri.parse(bad)), isFalse);
    }
  });
  test('Only approved account link purposes are accepted', () {
    const host = 'https://$linkHost';
    for (final path in [
      '/auth/callback?code=test',
      '/verify-email#token_hash=test&type=signup',
      '/reset-password#token_hash=test&type=recovery'
    ]) {
      expect(validAccountLink(Uri.parse('$host$path')), isTrue);
    }
    for (final value in [
      'http://$linkHost/auth/callback?code=x',
      '$host.evil.invalid/auth/callback?code=x',
      '$host:8443/auth/callback?code=x',
      'https://user@$linkHost/auth/callback?code=x',
      '$host/auth/callback?code=',
      '$host/auth/callback?code=x&code=y',
      '$host/auth/callback?code=x&error=denied',
      '$host/auth/callback?code=x&token_hash=y',
      '$host/auth/callback?code=x#unexpected',
      '$host/verify-email#token_hash=x&type=signup&code=y',
      '$host/reset-password#token_hash=%20&type=recovery',
      '$host/reset-password#token_hash=x&type=signup',
      '$host/verify-email#token_hash=x&token_hash=y&type=signup',
      '$host/verify-email?token_hash=x&type=signup',
      '$host/unknown'
    ]) {
      expect(validAccountLink(Uri.parse(value)), isFalse, reason: value);
    }
  });
  test('Session restoration and PKCE keys remain independent in mock storage',
      () async {
    FlutterSecureStorage.setMockInitialValues({});
    const vault = Vault();
    expect(await vault.hasAccessToken(), isFalse);
    await vault.persistSession('fixture');
    await vault.setItem(key: 'pkce', value: 'verifier');
    expect(await const Vault().accessToken(), 'fixture');
    await vault.removePersistedSession();
    expect(await vault.hasAccessToken(), isFalse);
    expect(await vault.getItem(key: 'pkce'), 'verifier');
    await vault.removeItem(key: 'pkce');
    expect(await vault.getItem(key: 'pkce'), isNull);
  });
}
