import 'dart:convert';
import 'dart:io';

/// Read-only development API client. No credentials or financial operations.
class QbitApiClient {
  const QbitApiClient({
    this.baseUrl = const String.fromEnvironment(
      'QBIT_API_URL',
      defaultValue: 'http://10.0.2.2:8080',
    ),
  });
  final String baseUrl;

  Future<Map<String, dynamic>> health() async {
    final client = HttpClient()..connectionTimeout = const Duration(seconds: 3);
    try {
      final uri = Uri.parse(baseUrl).resolve('/health');
      final request = await client.getUrl(uri);
      final response = await request.close().timeout(
        const Duration(seconds: 5),
      );
      if (response.statusCode != 200) throw StateError('API unavailable');
      final text = await response.transform(utf8.decoder).join();
      return jsonDecode(text) as Map<String, dynamic>;
    } finally {
      client.close(force: true);
    }
  }
}
