import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:qbit_mobile/main.dart';

void main() {
  testWidgets('sandbox routes and execution lock', (tester) async {
    await tester.pumpWidget(const QbitApp());
    await tester.pump(const Duration(milliseconds: 700));
    await tester.tap(find.text('Explore sandbox'));
    await tester.pumpAndSettle();
    expect(find.text('Virtual portfolio preview'), findsOneWidget);
    await tester.tap(find.text('Trade'));
    await tester.pumpAndSettle();
    expect(find.text('Order execution disabled'), findsOneWidget);
    expect(
        tester
            .widget<FilledButton>(
                find.widgetWithText(FilledButton, 'Order execution disabled'))
            .onPressed,
        isNull);
    await tester.tap(find.text('Wallet'));
    await tester.pumpAndSettle();
    expect(
        tester
            .widget<FilledButton>(
                find.widgetWithText(FilledButton, 'Deposit disabled'))
            .onPressed,
        isNull);
    expect(
        tester
            .widget<OutlinedButton>(
                find.widgetWithText(OutlinedButton, 'Withdrawal disabled'))
            .onPressed,
        isNull);
  });
}
