import 'package:material_ui/material_ui.dart';

import 'api_client.dart';

void main() => runApp(const QbitApp());

class QbitApp extends StatefulWidget {
  const QbitApp({super.key});
  @override
  State<QbitApp> createState() => _QbitAppState();
}

class _QbitAppState extends State<QbitApp> {
  ThemeMode mode = ThemeMode.dark;
  @override
  Widget build(BuildContext context) {
    final dark = ColorScheme.fromSeed(
      seedColor: const Color(0xFF79E6AE),
      brightness: Brightness.dark,
    );
    final light = ColorScheme.fromSeed(
      seedColor: const Color(0xFF087951),
      brightness: Brightness.light,
    );
    return MaterialApp(
      title: 'Qbit Exchange',
      debugShowCheckedModeBanner: false,
      themeMode: mode,
      theme: ThemeData(useMaterial3: true, colorScheme: light),
      darkTheme: ThemeData(
        useMaterial3: true,
        colorScheme: dark,
        scaffoldBackgroundColor: const Color(0xff0a1014),
      ),
      home: Splash(
        onTheme: () => setState(
          () =>
              mode = mode == ThemeMode.dark ? ThemeMode.light : ThemeMode.dark,
        ),
      ),
    );
  }
}

class Splash extends StatefulWidget {
  const Splash({super.key, required this.onTheme});
  final VoidCallback onTheme;
  @override
  State<Splash> createState() => _SplashState();
}

class _SplashState extends State<Splash> {
  bool showIntro = false;
  @override
  void initState() {
    super.initState();
    Future<void>.delayed(const Duration(milliseconds: 600), () {
      if (mounted) setState(() => showIntro = true);
    });
  }

  @override
  Widget build(BuildContext context) {
    if (showIntro) return Onboarding(onTheme: widget.onTheme);
    return const Scaffold(
      body: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(Icons.blur_circular, size: 66),
            SizedBox(height: 16),
            Text(
              'Qbit Exchange',
              style: TextStyle(fontSize: 28, fontWeight: FontWeight.bold),
            ),
            SizedBox(height: 16),
            CircularProgressIndicator(),
          ],
        ),
      ),
    );
  }
}

class Onboarding extends StatelessWidget {
  const Onboarding({super.key, required this.onTheme});
  final VoidCallback onTheme;
  @override
  Widget build(BuildContext context) => Scaffold(
        body: SafeArea(
          child: Padding(
            padding: const EdgeInsets.all(24),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Icon(
                  Icons.show_chart,
                  size: 80,
                  color: Theme.of(context).colorScheme.primary,
                ),
                const SizedBox(height: 25),
                const Text(
                  'Markets move.\nMove with clarity.',
                  style: TextStyle(fontSize: 34, fontWeight: FontWeight.bold),
                ),
                const SizedBox(height: 16),
                const Text(
                    'Next-Generation Multi-Asset Futures Trading Platform'),
                const SizedBox(height: 24),
                const SandboxNotice(),
                const SizedBox(height: 30),
                SizedBox(
                  width: double.infinity,
                  child: FilledButton(
                    onPressed: () => Navigator.of(context).pushReplacement(
                      MaterialPageRoute<void>(
                        builder: (_) => Dashboard(onTheme: onTheme),
                      ),
                    ),
                    child: const Text('Explore sandbox'),
                  ),
                ),
                SizedBox(
                  width: double.infinity,
                  child: OutlinedButton(
                    onPressed: () => Navigator.of(context).push(
                      MaterialPageRoute<void>(
                        builder: (_) => const AuthLayout(register: false),
                      ),
                    ),
                    child: const Text('Sign in preview'),
                  ),
                ),
              ],
            ),
          ),
        ),
      );
}

class SandboxNotice extends StatelessWidget {
  const SandboxNotice({super.key});
  @override
  Widget build(BuildContext context) => Card(
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Row(
            children: [
              Icon(
                Icons.shield_outlined,
                color: Theme.of(context).colorScheme.primary,
              ),
              const SizedBox(width: 10),
              const Expanded(
                child: Text(
                  'Synthetic sandbox only. No accounts, execution, or real funds.',
                ),
              ),
            ],
          ),
        ),
      );
}

class AuthLayout extends StatelessWidget {
  const AuthLayout({super.key, required this.register});
  final bool register;
  @override
  Widget build(BuildContext context) => Scaffold(
        appBar: AppBar(title: Text(register ? 'Registration' : 'Sign in')),
        body: ListView(
          padding: const EdgeInsets.all(24),
          children: [
            const SandboxNotice(),
            const SizedBox(height: 20),
            if (register)
              const TextField(
                enabled: false,
                decoration: InputDecoration(labelText: 'Full name'),
              ),
            const TextField(
              enabled: false,
              decoration: InputDecoration(labelText: 'Email address'),
            ),
            const TextField(
              enabled: false,
              obscureText: true,
              decoration: InputDecoration(labelText: 'Password'),
            ),
            const SizedBox(height: 16),
            FilledButton(
              onPressed: null,
              child: Text(register ? 'Register disabled' : 'Sign in disabled'),
            ),
            TextButton(
              onPressed: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => AuthLayout(register: !register),
                ),
              ),
              child:
                  Text(register ? 'Back to sign in' : 'Registration preview'),
            ),
          ],
        ),
      );
}

class Dashboard extends StatefulWidget {
  const Dashboard({super.key, required this.onTheme});
  final VoidCallback onTheme;
  @override
  State<Dashboard> createState() => _DashboardState();
}

class _DashboardState extends State<Dashboard> {
  int index = 0;
  String apiStatus = 'Not checked';
  static const titles = [
    'Dashboard',
    'Markets',
    'Trading',
    'Wallet',
    'Profile',
  ];
  static const instruments = [
    'BTC · Bitcoin',
    'ETH · Ethereum',
    'SOL · Solana',
    'XRP · XRP',
    'BNB · BNB',
    'GOLD · Gold',
    'SILVER · Silver',
    'CRUDEOIL · Crude Oil',
    'NATURALGAS · Natural Gas',
  ];
  Future<void> checkApi() async {
    setState(() => apiStatus = 'Checking…');
    try {
      final result = await const QbitApiClient().health();
      if (mounted) {
        setState(
          () => apiStatus =
              result['status'] == 'ok' ? 'API available' : 'API unavailable',
        );
      }
    } catch (_) {
      if (mounted) setState(() => apiStatus = 'API unavailable');
    }
  }

  Widget content() {
    switch (index) {
      case 1:
        return Column(
          children: instruments
              .map(
                (name) => Card(
                  child: ListTile(
                    leading: const Icon(Icons.candlestick_chart),
                    title: Text(name),
                    subtitle: const Text('Synthetic catalog'),
                  ),
                ),
              )
              .toList(),
        );
      case 2:
        return const Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Card(
              child: Padding(
                padding: EdgeInsets.all(24),
                child: Column(
                  children: [
                    Icon(Icons.show_chart, size: 65),
                    Text('Trading chart layout'),
                    Text('Synthetic preview only'),
                  ],
                ),
              ),
            ),
            TextField(
              enabled: false,
              decoration: InputDecoration(labelText: 'Quantity'),
            ),
            FilledButton(
              onPressed: null,
              child: Text('Order execution disabled'),
            ),
          ],
        );
      case 3:
        return const Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Card(
              child: ListTile(
                title: Text('Virtual starting balance preview'),
                subtitle: Text('₹1,00,000', style: TextStyle(fontSize: 28)),
              ),
            ),
            FilledButton(onPressed: null, child: Text('Deposit disabled')),
            OutlinedButton(onPressed: null, child: Text('Withdrawal disabled')),
          ],
        );
      case 4:
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const Card(
              child: ListTile(
                leading: Icon(Icons.account_circle),
                title: Text('Profile'),
                subtitle: Text('Not signed in'),
              ),
            ),
            OutlinedButton(
              onPressed: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => const AuthLayout(register: false),
                ),
              ),
              child: const Text('Sign in preview'),
            ),
          ],
        );
      default:
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const Card(
              child: ListTile(
                title: Text('Virtual portfolio preview'),
                subtitle: Text('₹1,00,000', style: TextStyle(fontSize: 27)),
              ),
            ),
            const Card(
              child: ListTile(
                leading: Icon(Icons.public),
                title: Text('9 supported instruments'),
                subtitle: Text('Crypto and MCX commodities'),
              ),
            ),
            Card(
              child: ListTile(
                leading: const Icon(Icons.monitor_heart_outlined),
                title: const Text('Development API'),
                subtitle: Text(apiStatus),
                trailing: IconButton(
                  tooltip: 'Check API',
                  onPressed: checkApi,
                  icon: const Icon(Icons.refresh),
                ),
              ),
            ),
          ],
        );
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
        appBar: AppBar(
          title: Text('Qbit · ${titles[index]}'),
          actions: [
            IconButton(
              tooltip: 'Change theme',
              onPressed: widget.onTheme,
              icon: const Icon(Icons.brightness_6),
            ),
          ],
        ),
        body: SafeArea(
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              const SandboxNotice(),
              const SizedBox(height: 12),
              content(),
            ],
          ),
        ),
        bottomNavigationBar: NavigationBar(
          selectedIndex: index,
          onDestinationSelected: (i) => setState(() => index = i),
          destinations: const [
            NavigationDestination(
              icon: Icon(Icons.dashboard_outlined),
              label: 'Home',
            ),
            NavigationDestination(icon: Icon(Icons.list_alt), label: 'Markets'),
            NavigationDestination(icon: Icon(Icons.show_chart), label: 'Trade'),
            NavigationDestination(
              icon: Icon(Icons.account_balance_wallet_outlined),
              label: 'Wallet',
            ),
            NavigationDestination(
              icon: Icon(Icons.person_outline),
              label: 'Profile',
            ),
          ],
        ),
      );
}
