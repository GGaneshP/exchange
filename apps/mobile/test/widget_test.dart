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
  });
}
