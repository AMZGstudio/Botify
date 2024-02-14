import 'package:flutter/material.dart';
import 'package:client/objects/shared_data.dart';

class SettingsPage extends StatefulWidget {
  const SettingsPage({super.key});

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  final SharedData _data = SharedData();
  Map<String, bool> settings = {};

  @override
  Widget build(BuildContext context) {
    settings = _data.settings;
    var isSystemTheme = _data.isSystemTheme;
    return Scaffold(
      appBar: AppBar(
        title: const Text('Settings'),
      ),
      body: Padding(
        padding: const EdgeInsets.all(8.0),
        child: ListView.separated(
          itemCount: settings.entries.length,
          separatorBuilder: (BuildContext context, int index) {
            return const Divider(color: Colors.grey);
          },
          itemBuilder: (BuildContext context, int index) {
            var entry = settings.entries.elementAt(index);
            return Padding(
              padding: const EdgeInsets.all(8.0),
              child: Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: <Widget>[
                  Text(entry.key),
                  Switch(
                    value: entry.value,
                    onChanged: (bool value) {
                      setState(() {
                        settings[entry.key] = value;
                        if (entry.key == "system theme") {
                          isSystemTheme.add(value);
                        }
                      });
                    },
                  ),
                ],
              ),
            );
          },
        ),
      ),
    );
  }
}
