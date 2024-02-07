import 'package:flutter/material.dart';

class SettingsPage extends StatefulWidget {
  const SettingsPage({super.key});

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  Map<String, bool> settings = {
    'Setting 1': false,
    'Setting 2': false,
    'Setting 3': false,
    // Add more settings if needed
  };

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Settings'),
      ),
      body: ListView(
        children: settings.entries.map((entry) {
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
                    });
                  },
                ),
              ],
            ),
          );
        }).toList(),
      ),
    );
  }
}
