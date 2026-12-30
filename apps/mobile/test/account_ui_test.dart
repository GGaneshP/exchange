import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:material_ui/material_ui.dart';
import 'package:qbit_mobile/accounts.dart';
import 'package:qbit_mobile/main.dart';
import 'package:supabase_flutter/supabase_flutter.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  testWidgets(
      'Configured sandbox shows login, registration and recovery without sending credentials',
      (tester) async {
    FlutterSecureStorage.setMockInitialValues({});
    project = 'https://example.invalid';
    publishable = 'sb_publishable_fixture';
    sandboxOrigin = 'https://example.invalid';
    await tester.runAsync(initAccounts);
    addTearDown(() async {
      await Supabase.instance.dispose();
      project = '';
      publishable = '';
      sandboxOrigin = null;
    });
    await tester.pumpWidget(MaterialApp(home: Onboarding(onTheme: () {})));
    expect(find.text('Login'), findsOneWidget);
    expect(find.text('Create account'), findsOneWidget);
    await tester.tap(find.text('Login'));
    await tester.pumpAndSettle();
    expect(find.text('Email'), findsOneWidget);
    expect(find.text('Password'), findsOneWidget);
    expect(find.text('Continue with Google'), findsOneWidget);
    await tester.tap(find.text('Forgot password?'));
    await tester.pumpAndSettle();
    expect(find.text('Forgot password'), findsWidgets);
    await tester.pageBack();
    await tester.pumpAndSettle();
    await tester.ensureVisible(find.text('Create account'));
    await tester.tap(find.text('Create account'));
    await tester.pumpAndSettle();
    expect(find.text('Confirm password'), findsOneWidget);
    final submit = find.widgetWithText(FilledButton, 'Register');
    await tester.scrollUntilVisible(submit, 100,
        scrollable: find.byType(Scrollable).first);
    await tester.tap(submit);
    await tester.pumpAndSettle();
    await tester.drag(find.byType(ListView), const Offset(0, 600));
    await tester.pumpAndSettle();
    expect(find.textContaining('Match both passwords'), findsOneWidget);
  });
}
