import 'package:flutter_test/flutter_test.dart';
import 'package:propestindo_teknisi/data/outbox.dart';
import 'package:propestindo_teknisi/data/repository.dart';

Map<String, dynamic> draft() => <String, dynamic>{
      'checked_in': true,
      'submitted': false,
      'findings': [],
      'treatments': [],
      'recommendations': [],
      'station_checks': [],
      'photos': <Map<String, dynamic>>[
        {'id': 'f1', 'owner_type': 'report', 'owner_id': null, 'path': '/tmp/f1.jpg', 'caption': null},
      ],
      'signatures': <String, dynamic>{},
    };

void main() {
  test('tanda tangan yang baru dibuat (Map<String, String>) tetap bisa dikirim tanpa buka ulang layar', () async {
    final d = draft();
    final sigs = d['signatures'] as Map<String, dynamic>;
    // Persis seperti layar sebelum perbaikan: literal tanpa tipe menjadi Map<String, String>.
    sigs['technician'] = {'name': 'Teknisi', 'path': '/tmp/t.png', 'signed_at': '2026-12-21T07:00:00Z'};
    sigs['pic'] = {'name': 'PIC', 'path': '/tmp/p.png', 'signed_at': '2026-12-21T07:01:00Z'};
    expect(sigs['pic'], isA<Map<String, String>>());

    final store = MemoryOutboxStore();
    await queueSubmit(store, 'v1', d);

    expect(store.items.map((x) => x.kind).toList(), ['report', 'attachment', 'signature', 'signature', 'submit']);
    expect(d['submitted'], isTrue);
    expect((d['signatures'] as Map)['pic']['queued'], isTrue);

    // Kirim ulang tanpa resend: foto dan tanda tangan tidak diantrikan dua kali.
    final again = MemoryOutboxStore();
    await queueSubmit(again, 'v1', d);
    expect(again.items.map((x) => x.kind).toList(), ['report', 'submit']);
  });
}
