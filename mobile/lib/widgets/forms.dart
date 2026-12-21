import 'package:material_ui/material_ui.dart';

import 'package:flutter/services.dart';

import '../theme.dart';
import 'ui.dart';

/// Dropdown sederhana dari daftar map {id, label}.
class Pick extends StatelessWidget {
  const Pick({super.key, required this.label, required this.value, required this.items, required this.onChanged, this.allowEmpty = false});
  final String label;
  final String? value;
  final Map<String, String> items;
  final ValueChanged<String?> onChanged;
  final bool allowEmpty;

  @override
  Widget build(BuildContext context) {
    final v = items.containsKey(value) ? value : null;
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: DropdownButtonFormField<String>(
        initialValue: v,
        isExpanded: true,
        decoration: InputDecoration(labelText: label),
        items: [
          if (allowEmpty) const DropdownMenuItem<String>(value: null, child: Text('-')),
          for (final e in items.entries) DropdownMenuItem(value: e.key, child: Text(e.value, overflow: TextOverflow.ellipsis)),
        ],
        onChanged: onChanged,
      ),
    );
  }
}

class Field extends StatelessWidget {
  const Field({super.key, required this.label, required this.value, required this.onChanged, this.maxLines = 1});
  final String label;
  final String? value;
  final ValueChanged<String> onChanged;
  final int maxLines;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: TextFormField(
        initialValue: value,
        maxLines: maxLines,
        decoration: InputDecoration(labelText: label),
        onChanged: onChanged,
      ),
    );
  }
}

/// Isian angka bulat (>= 0) dengan tombol - dan +. Nilai kosong = null.
/// Dipakai untuk jumlah temuan dan jumlah tangkapan (bahan grafik per kunjungan).
class NumberField extends StatefulWidget {
  const NumberField({super.key, required this.label, required this.value, required this.onChanged, this.helper});
  final String label;
  final int? value;
  final ValueChanged<int?> onChanged;
  final String? helper;

  @override
  State<NumberField> createState() => _NumberFieldState();
}

class _NumberFieldState extends State<NumberField> {
  late final TextEditingController _c = TextEditingController(text: widget.value?.toString() ?? '');

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  int? get _value => int.tryParse(_c.text);

  void _set(int? v) {
    final text = v?.toString() ?? '';
    _c.value = TextEditingValue(text: text, selection: TextSelection.collapsed(offset: text.length));
    widget.onChanged(v);
    setState(() {});
  }

  Widget _btn(IconData icon, VoidCallback? onTap) => SizedBox(
        width: 52,
        height: 52,
        child: IconButton.filledTonal(
          onPressed: onTap,
          icon: Icon(icon),
          style: IconButton.styleFrom(
            backgroundColor: AppColors.green50,
            foregroundColor: AppColors.green800,
            shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
          ),
        ),
      );

  @override
  Widget build(BuildContext context) {
    final v = _value ?? 0;
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
        _btn(Icons.remove, v > 0 ? () => _set(v - 1) : null),
        const SizedBox(width: 8),
        Expanded(
          child: TextField(
            controller: _c,
            keyboardType: TextInputType.number,
            inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(6)],
            textAlign: TextAlign.center,
            style: const TextStyle(fontWeight: FontWeight.w800, fontSize: 18),
            decoration: InputDecoration(labelText: widget.label, helperText: widget.helper, helperMaxLines: 2, hintText: '0'),
            onChanged: (t) {
              widget.onChanged(int.tryParse(t));
              setState(() {});
            },
          ),
        ),
        const SizedBox(width: 8),
        _btn(Icons.add, () => _set(v + 1)),
      ]),
    );
  }
}

/// Membuka form di bottom sheet. `build` menerima map yang diedit dan setState lokal.
/// Mengembalikan map hasil jika disimpan, atau null jika dibatalkan.
Future<Map<String, dynamic>?> editSheet(
  BuildContext context, {
  required String title,
  required Map<String, dynamic> initial,
  required List<Widget> Function(Map<String, dynamic> m, void Function(VoidCallback) set) build,
  String? Function(Map<String, dynamic> m)? validate,
}) {
  final m = Map<String, dynamic>.from(initial);
  String? error;
  return showModalBottomSheet<Map<String, dynamic>>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    builder: (c) => StatefulBuilder(
      builder: (c, set) => Padding(
        padding: EdgeInsets.fromLTRB(20, 0, 20, MediaQuery.of(c).viewInsets.bottom + 20),
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(title, style: Theme.of(c).textTheme.titleLarge),
              const SizedBox(height: 18),
              ...build(m, set),
              if (error != null)
                Padding(
                  padding: const EdgeInsets.only(bottom: 12),
                  child: Notice(icon: Icons.error_outline, text: error!, tone: Tone.danger),
                ),
              const SizedBox(height: 4),
              FilledButton(
                onPressed: () {
                  final err = validate?.call(m);
                  if (err != null) {
                    set(() => error = err);
                    return;
                  }
                  Navigator.pop(c, m);
                },
                child: const Text('Simpan'),
              ),
            ],
          ),
        ),
      ),
    ),
  );
}
