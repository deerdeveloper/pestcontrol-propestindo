import 'package:intl/intl.dart';
import 'package:uuid/uuid.dart';

import 'api.dart';
import 'local_db.dart';
import 'outbox.dart';
import 'sync.dart';

const uuid = Uuid();

/// Mengambil data dari server bila online, dan memakai cache lokal bila offline.
class Repository {
  Repository._();
  static final Repository instance = Repository._();
  final _db = LocalDb.instance;
  final _api = Api.instance;

  Future<T> _cached<T>(String key, Future<dynamic> Function() fetch) async {
    try {
      final data = await fetch();
      await _db.putCache(key, data as Object);
      return data as T;
    } on ApiException catch (e) {
      if (!e.isNetwork) rethrow;
      final cached = await _db.getCache(key);
      if (cached == null) rethrow;
      return cached as T;
    }
  }

  Future<Map<String, dynamic>> catalog() => _cached('catalog', () => _api.get('/catalog'));

  /// Kunjungan 7 hari ke belakang sampai 30 hari ke depan.
  Future<List<dynamic>> myVisits() {
    final f = DateFormat('yyyy-MM-dd');
    final now = DateTime.now();
    final from = f.format(now.subtract(const Duration(days: 7)));
    final to = f.format(now.add(const Duration(days: 30)));
    return _cached('my_visits', () => _api.get('/me/visits?from=$from&to=$to'));
  }

  Future<Map<String, dynamic>> bundle(String visitId) => _cached('bundle:$visitId', () => _api.get('/visits/$visitId/bundle'));

  /// Mengunduh katalog dan bundle semua kunjungan supaya siap dipakai offline.
  Future<void> prefetch(List<dynamic> visits) async {
    await catalog();
    for (final v in visits) {
      if (['scheduled', 'in_progress', 'revision'].contains(v['status'])) {
        try {
          await bundle(v['id'] as String);
        } catch (_) {}
      }
    }
  }

  /// Draf laporan lokal. Jika belum ada, dibuat dari laporan di server (misal saat revisi).
  Future<Map<String, dynamic>> draft(String visitId, Map<String, dynamic> doc) async {
    final existing = await _db.getDraft(visitId);
    if (existing != null) return existing;
    final r = doc['report'] as Map<String, dynamic>?;
    List<Map<String, dynamic>> rows(String k, List<String> keep) => [
          for (final x in (r?[k] as List? ?? const []))
            {for (final f in keep) f: (x as Map)[f]}
        ];
    return {
      'checked_in': r != null,
      'submitted': false,
      'started_at': r?['started_at'],
      'pic_name': r?['pic_name'] ?? doc['pic']?['name'],
      'general_notes': r?['general_notes'],
      'findings': rows('findings', ['id', 'pest_type_id', 'area_id', 'area_text', 'level', 'pest_count', 'is_active', 'remarks']),
      'treatments': rows('treatments', ['id', 'method_id', 'area_id', 'area_text', 'chemical_id', 'dose_text', 'quantity_used', 'equipment']),
      'recommendations': rows('recommendations', ['id', 'category', 'risk_finding', 'recommendation']),
      'station_checks': rows('station_checks', ['id', 'station_id', 'status', 'bait_consumption', 'catch_count', 'finding']),
      'photos': <Map<String, dynamic>>[],
      'signatures': <String, dynamic>{},
    };
  }

  Future<void> saveDraft(String visitId, Map<String, dynamic> d) => _db.saveDraft(visitId, d);

  Future<void> checkIn(String visitId, Map<String, dynamic> d, {double? lat, double? lng}) async {
    final now = DateTime.now().toUtc().toIso8601String();
    d['checked_in'] = true;
    d['started_at'] ??= now;
    await _db.saveDraft(visitId, d);
    await _db.enqueue(visitId, 'start', {'started_at': d['started_at'], 'lat': lat, 'lng': lng});
    SyncService.instance.run();
  }

  /// Mengantrikan seluruh laporan: isi, foto, tanda tangan, lalu kirim untuk review.
  ///
  /// [resend] dipakai bila laporan pernah dikirim tetapi server belum menerimanya dan antrian
  /// di HP sudah kosong (misal data antrian hilang): semua foto dan tanda tangan diantrikan lagi.
  /// Aman diulang karena server mengabaikan data yang sudah ada.
  Future<void> submit(String visitId, Map<String, dynamic> d, {bool resend = false}) async {
    await queueSubmit(_db, visitId, d, resend: resend);
    await _db.saveDraft(visitId, d);
  }
}

/// Mengantrikan seluruh laporan: isi, foto, tanda tangan, lalu kirim untuk review.
/// Dipisah dari [Repository] supaya bisa diuji tanpa database HP.
Future<void> queueSubmit(OutboxStore store, String visitId, Map<String, dynamic> d, {bool resend = false}) async {
  d['finished_at'] ??= DateTime.now().toUtc().toIso8601String();
  await store.enqueue(visitId, 'report', {
    'pic_name': d['pic_name'],
    'general_notes': d['general_notes'],
    'started_at': d['started_at'],
    'finished_at': d['finished_at'],
    'findings': d['findings'],
    'treatments': d['treatments'],
    'recommendations': d['recommendations'],
    'station_checks': d['station_checks'],
  });
  // Salin ke Map<String, dynamic> supaya penanda 'queued' selalu bisa ditulis,
  // apa pun tipe map yang dibuat layar (mis. Map<String, String> dari literal).
  final photos = [for (final x in d['photos'] as List) Map<String, dynamic>.from(x as Map)];
  d['photos'] = photos;
  for (final ph in photos) {
    if (ph['queued'] == true && !resend) continue;
    await store.enqueue(visitId, 'attachment', {...ph}..remove('queued'));
    ph['queued'] = true;
  }
  final sigs = Map<String, dynamic>.from(d['signatures'] as Map);
  d['signatures'] = sigs;
  for (final role in ['technician', 'pic']) {
    if (sigs[role] == null) continue;
    final s = sigs[role] = Map<String, dynamic>.from(sigs[role] as Map);
    if (s['queued'] == true && !resend) continue;
    await store.enqueue(visitId, 'signature', {'role': role, 'name': s['name'], 'path': s['path'], 'signed_at': s['signed_at']});
    s['queued'] = true;
  }
  await store.enqueue(visitId, 'submit', {});
  d['submitted'] = true;
}
