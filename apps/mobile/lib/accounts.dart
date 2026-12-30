import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';
import 'package:flutter/services.dart' show rootBundle;
import 'package:app_links/app_links.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:material_ui/material_ui.dart';
import 'package:supabase_flutter/supabase_flutter.dart';

String project = const String.fromEnvironment('SUPABASE_URL');
String publishable = const String.fromEnvironment('SUPABASE_PUBLISHABLE_KEY');
const apiRoot = String.fromEnvironment('QBIT_API_URL');
const linkHost = String.fromEnvironment('QBIT_LINK_HOST',
    defaultValue: 'accounts.example.invalid');
String? sandboxOrigin;
bool get configured =>
    project.startsWith('https://') &&
    publishable.startsWith('sb_publishable_') &&
    (apiRoot.startsWith('https://') || sandboxOrigin != null);

bool validRelay(Uri uri) {
  final q = uri.queryParametersAll;
  return uri.scheme == 'qbitaccounts' &&
      uri.host == 'signin' &&
      !uri.hasPort &&
      uri.userInfo.isEmpty &&
      uri.path == '/auth/callback' &&
      !uri.hasFragment &&
      q.length == 2 &&
      q['state']?.length == 1 &&
      q['code']?.length == 1 &&
      RegExp(r'^android_[a-zA-Z0-9_-]{43}$').hasMatch(q['state']!.single) &&
      RegExp(r'^[a-zA-Z0-9_-]{16,256}$').hasMatch(q['code']!.single);
}

Future<void> startGoogle() async {
  var redirect = 'https://$linkHost/auth/callback';
  if (sandboxOrigin != null) {
    final random = Random.secure();
    final state =
        'android_${base64Url.encode(List.generate(32, (_) => random.nextInt(256))).replaceAll('=', '')}';
    await const Vault().setItem(key: 'oauth.state', value: state);
    redirect = '$sandboxOrigin/auth/callback?state=$state';
  }
  await auth.signInWithOAuth(OAuthProvider.google, redirectTo: redirect);
}

GoTrueClient get auth => Supabase.instance.client.auth;

// Only accept the configured HTTPS origin and one purpose-specific credential.
bool validAccountLink(Uri uri) {
  if (sandboxOrigin != null) return validRelay(uri);
  if (uri.scheme != 'https' ||
      uri.host != linkHost ||
      uri.port != 443 ||
      uri.userInfo.isNotEmpty) {
    return false;
  }
  try {
    if (uri.path == '/auth/callback') {
      final codes = uri.queryParametersAll['code'];
      return !uri.hasFragment &&
          uri.queryParametersAll.length == 1 &&
          codes != null &&
          codes.length == 1 &&
          codes.single.trim().isNotEmpty;
    }
    const types = {'/verify-email': 'signup', '/reset-password': 'recovery'};
    if (!types.containsKey(uri.path) || uri.hasQuery) return false;
    final fields = Uri(query: uri.fragment).queryParametersAll;
    final hashes = fields['token_hash'];
    final kinds = fields['type'];
    return fields.length == 2 &&
        hashes != null &&
        hashes.length == 1 &&
        hashes.single.trim().isNotEmpty &&
        kinds != null &&
        kinds.length == 1 &&
        kinds.single == types[uri.path];
  } on FormatException {
    return false;
  }
}

class Vault extends LocalStorage implements GotrueAsyncStorage {
  const Vault();
  static const store = FlutterSecureStorage();
  @override
  Future<void> initialize() async {}
  @override
  Future<String?> accessToken() => getItem(key: 'qbit.session');
  @override
  Future<bool> hasAccessToken() async => await accessToken() != null;
  @override
  Future<void> persistSession(String persistSessionString) =>
      setItem(key: 'qbit.session', value: persistSessionString);
  @override
  Future<void> removePersistedSession() => removeItem(key: 'qbit.session');
  @override
  Future<String?> getItem({required String key}) => store.read(key: key);
  @override
  Future<void> setItem({required String key, required String value}) =>
      store.write(key: key, value: value);
  @override
  Future<void> removeItem({required String key}) => store.delete(key: key);
}

Future<void> initAccounts() async {
  if (Platform.isAndroid && project.isEmpty && apiRoot.isEmpty) {
    final c = jsonDecode(await rootBundle.loadString('assets/sandbox.json'));
    if (c is Map &&
        RegExp(r'^https://[a-z0-9]{20}\.supabase\.co$')
            .hasMatch(c['url'] ?? '') &&
        RegExp(r'^https://[a-z0-9]+--3000--preview\.chatgpt\.site$')
            .hasMatch(c['origin'] ?? '') &&
        (c['key'] as String? ?? '').startsWith('sb_publishable_')) {
      project = c['url'];
      publishable = c['key'];
      sandboxOrigin = c['origin'];
    }
  }
  if (!configured) return;
  await Supabase.initialize(
      url: project,
      publishableKey: publishable,
      debug: false,
      authOptions: const FlutterAuthClientOptions(
          localStorage: Vault(),
          pkceAsyncStorage: Vault(),
          authFlowType: AuthFlowType.pkce,
          detectSessionInUri: false));
}

Future<Map<String, dynamic>> request(String path,
    [String method = 'GET', Map<String, dynamic>? data]) async {
  final client = HttpClient()..connectionTimeout = const Duration(seconds: 8);
  try {
    if (auth.currentSession == null) throw StateError('Signed out');
    if (auth.currentSession!.isExpired) await auth.refreshSession();
    if (sandboxOrigin != null) {
      final op = switch ((path, method)) {
        ('profile', 'GET') => 'profile',
        ('profile', 'PATCH') => 'profile.update',
        ('profile/settings', 'GET') => 'settings',
        ('profile/settings', 'PATCH') => 'settings.update',
        ('kyc/status', 'GET') => 'kyc',
        ('kyc/sandbox', 'POST') => 'submit',
        ('auth/logout', 'POST') => 'logout',
        ('auth/logout-all', 'POST') => 'logout_all',
        _ => throw StateError('Unsupported mobile operation')
      };
      final result =
          await Supabase.instance.client.rpc('qbit_account', params: {
        'op': op,
        'payload': {...?data, 'device': 'Android · Qbit Accounts'}
      }).timeout(const Duration(seconds: 15));
      return Map<String, dynamic>.from(result as Map);
    }
    final req =
        await client.openUrl(method, Uri.parse('$apiRoot/api/v1/$path'));
    req.followRedirects = false;
    req.headers
        .set('Authorization', 'Bearer ${auth.currentSession!.accessToken}');
    req.headers.set('X-Qbit', '1');
    req.headers.contentType = ContentType.json;
    if (data != null) req.write(jsonEncode(data));
    final res = await req.close().timeout(const Duration(seconds: 10));
    if (res.statusCode != 200) throw StateError('Access denied');
    return jsonDecode(await utf8.decoder.bind(res).join())
        as Map<String, dynamic>;
  } finally {
    client.close(force: true);
  }
}

class AccountEntry extends StatefulWidget {
  const AccountEntry({super.key, required this.child});
  final Widget child;
  @override
  State<AccountEntry> createState() => _EntryState();
}

class _EntryState extends State<AccountEntry> {
  StreamSubscription<Uri>? links;
  Uri? last;
  @override
  void initState() {
    super.initState();
    if (!configured) return;
    final app = AppLinks();
    links = app.uriLinkStream.listen(open, onError: (Object _) {});
    app.getInitialLink().then((uri) {
      if (!mounted || last != null) return;
      if (uri != null && validAccountLink(uri)) {
        open(uri);
      } else if (auth.currentSession != null) {
        open(null);
      }
    });
  }

  void open(Uri? uri) {
    if (!mounted) return;
    if (uri != null && (last == uri || !validAccountLink(uri))) return;
    last = uri;
    Navigator.of(context).pushAndRemoveUntil(
        MaterialPageRoute<void>(
            builder: (_) => AuthLayout(register: false, link: uri)),
        (route) => route.isFirst);
  }

  @override
  void dispose() {
    links?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => widget.child;
}

class AuthLayout extends StatefulWidget {
  const AuthLayout({super.key, required this.register, this.link});
  final bool register;
  final Uri? link;
  @override
  State<AuthLayout> createState() => _AuthState();
}

class _AuthState extends State<AuthLayout> {
  final fields = <String, TextEditingController>{};
  TextEditingController field(String name) =>
      fields.putIfAbsent(name, TextEditingController.new);
  String value(String name) => field(name).text.trim();
  String mode = 'Login', note = '';
  bool busy = false, agree = false, hide = true, emails = false;
  Map<String, dynamic> profile = {}, kyc = {};
  String hash = '';
  @override
  void dispose() {
    for (final f in fields.values) {
      f.dispose();
    }
    super.dispose();
  }

  @override
  void initState() {
    super.initState();
    if (!configured) return;
    final link = widget.link;
    if (link != null) {
      if (link.path == '/auth/callback') {
        run(() async {
          if (sandboxOrigin != null) {
            const vault = Vault();
            final state = await vault.getItem(key: 'oauth.state');
            if (!validRelay(link) ||
                state == null ||
                state != link.queryParameters['state']) {
              throw StateError('Invalid login response');
            }
            await vault.removeItem(key: 'oauth.state');
          }
          await auth.exchangeCodeForSession(link.queryParameters['code']!);
          await load();
        });
      } else {
        hash = Uri.splitQueryString(link.fragment)['token_hash'] ?? '';
        mode =
            link.path == '/reset-password' ? 'Reset password' : 'Confirm email';
      }
    } else if (auth.currentSession != null) {
      run(load);
    } else if (widget.register) {
      mode = 'Register';
    }
  }

  Future<void> load() async {
    final me = await request('profile');
    final settings = await request('profile/settings');
    kyc = await request('kyc/status');
    if (!mounted) return;
    profile = me;
    emails = settings['product_emails'] == true;
    field('Name').text = me['display_name'] ?? '';
    field('Country').text = me['country'] ?? '';
    field('Timezone').text = me['timezone'] ?? 'Asia/Kolkata';
    mode = 'My account';
  }

  Future<void> run(Future<void> Function() f) async {
    if (busy) return;
    setState(() {
      busy = true;
      note = '';
    });
    try {
      await f();
    } catch (_) {
      note =
          'Could not continue. Check your details, account access or link expiry.';
    } finally {
      if (mounted) {
        setState(() {
          busy = false;
        });
      }
    }
  }

  void switchMode(String next) {
    if (!mounted) return;
    setState(() {
      mode = next;
      note = '';
      field('Password').clear();
      field('Confirm password').clear();
    });
  }

  Future<void> submit() async {
    final email = value('Email').toLowerCase(), pass = field('Password').text;
    if (['Register', 'Reset password'].contains(mode) &&
        (!RegExp(r'^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[^a-zA-Z0-9]).{12,72}$')
                .hasMatch(pass) ||
            pass != field('Confirm password').text)) {
      note =
          'Match both passwords. Use 12–72 characters, mixed case, a digit and a symbol.';
      return;
    }
    switch (mode) {
      case 'Register':
        if (!agree ||
            value('Name').length < 2 ||
            value('Country').length != 2) {
          note = 'Check your name, country and consent.';
          return;
        }
        if (!RegExp(r'^[A-Za-z]{2}$').hasMatch(value('Country'))) {
          note = 'Enter a two-letter country code, for example IN.';
          return;
        }
        await auth.signUp(email: email, password: pass, data: {
          'full_name': value('Name'),
          'country': value('Country').toUpperCase(),
          'referral': value('Referral (optional)'),
          'terms': true,
          'privacy': true
        });
        switchMode('Login');
        note = 'Check your inbox for a confirmation link.';
        return;
      case 'Forgot password':
        await auth.resetPasswordForEmail(email);
        note = 'If eligible, check your email.';
        return;
      case 'Reset password':
        await auth.verifyOTP(type: OtpType.recovery, tokenHash: hash);
        await auth.updateUser(UserAttributes(password: pass));
        await auth.signOut(scope: SignOutScope.global);
        switchMode('Login');
        return;
      case 'Confirm email':
        await auth.verifyOTP(type: OtpType.signup, tokenHash: hash);
        break;
      default:
        await auth.signInWithPassword(email: email, password: pass);
    }
    if (!mounted) return;
    field('Password').clear();
    await load();
  }

  Widget input(String key, {bool secret = false}) => Padding(
      padding: const EdgeInsets.only(bottom: 14),
      child: TextField(
          controller: field(key),
          obscureText: secret && hide,
          enableSuggestions: !secret,
          autocorrect: false,
          decoration: InputDecoration(
              labelText: key,
              border: const OutlineInputBorder(),
              suffixIcon: secret
                  ? IconButton(
                      icon: const Icon(Icons.visibility),
                      onPressed: () => setState(() => hide = !hide))
                  : null)));
  Widget button(String label, Future<void> Function() task) => FilledButton(
      onPressed: busy ? null : () => run(task), child: Text(label));
  @override
  Widget build(BuildContext context) {
    final reg = mode == 'Register',
        login = mode == 'Login',
        reset = mode == 'Reset password';
    return Scaffold(
        appBar: AppBar(title: Text(mode)),
        body: ListView(padding: const EdgeInsets.all(22), children: [
          if (!configured)
            const Text(
                'Account services require the development configuration.')
          else ...[
            if (busy) const LinearProgressIndicator(),
            if (note.isNotEmpty) Text(note),
            if (mode == 'My account') ...[
              Text('${profile["email"]} · Verified · ${profile["status"]}'),
              Text('Customer ${profile["user_id"]}'),
              input('Name'),
              input('Country'),
              input('Timezone'),
              button('Save profile', () async {
                await request('profile', 'PATCH', {
                  'name': value('Name'),
                  'country': value('Country').toUpperCase(),
                  'timezone': value('Timezone')
                });
                await load();
              }),
              SwitchListTile(
                  title: const Text('Product emails'),
                  value: emails,
                  onChanged: (v) => run(() async {
                        await request(
                            'profile/settings', 'PATCH', {'product_emails': v});
                        await load();
                      })),
              Text(
                  'KYC sandbox · Synthetic only · ${kyc["status"]} ${kyc["reason"] ?? ""}'),
              if (['not_submitted', 'rejected'].contains(kyc['status']))
                button('Submit synthetic identity and address', () async {
                  await request(
                      'kyc/sandbox', 'POST', {'fixture': 'demo-pass'});
                  await load();
                }),
              button('Send password reset link', () async {
                await auth.resetPasswordForEmail(profile['email']);
                note = 'Check your inbox.';
              }),
            ] else ...[
              if (reg) input('Name'),
              if (reg || login || mode == 'Forgot password') input('Email'),
              if (reg || login || reset) input('Password', secret: true),
              if (reset || reg) input('Confirm password', secret: true),
              if (reg) ...[
                const Text('Country code (e.g. IN)'),
                input('Country'),
                input('Referral (optional)'),
                CheckboxListTile(
                    value: agree,
                    title: const Text('Accept terms and privacy policy'),
                    onChanged: (v) => setState(() => agree = v ?? false))
              ],
              button(mode, submit),
              if (login || reg) button('Continue with Google', startGoogle),
              if (login)
                TextButton(
                    onPressed: () => switchMode('Forgot password'),
                    child: const Text('Forgot password?')),
              TextButton(
                  onPressed: () => switchMode(login ? 'Register' : 'Login'),
                  child: Text(login ? 'Register' : 'Back to login')),
            ],
            if (auth.currentSession != null)
              for (final all in [false, true])
                button(all ? 'Sign out everywhere' : 'Sign out', () async {
                  try {
                    await request(
                        all ? 'auth/logout-all' : 'auth/logout', 'POST', {});
                  } finally {
                    await auth.signOut(scope: SignOutScope.local);
                    switchMode('Login');
                    profile = {};
                  }
                }),
          ]
        ]));
  }
}
