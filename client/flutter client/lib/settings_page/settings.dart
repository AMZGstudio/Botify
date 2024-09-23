import 'package:client/widgets/ip_input.dart';
import 'package:client/widgets/settings_card.dart';
import 'package:client/widgets/settings_card_expanded.dart';
import 'package:flutter/material.dart';
import 'package:client/objects/shared_data.dart';
import 'package:provider/provider.dart';
import 'package:client/utils/theme_provider.dart';

class SettingsPage extends StatefulWidget {
  const SettingsPage({super.key});

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  SharedData _data = SharedData();

  @override
  Widget build(BuildContext context) {
    _data = Provider.of<SharedData>(context);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Settings'),
      ),
      body: Padding(
        padding: const EdgeInsets.all(8.0),
        child: ListView(
          children: [
            SettingsCard(
              initialValue: _data.getSetting("darkTheme", null),
              title: "Theme",
              description: "Light mode or dark mode",
              icon: Icons.dark_mode_outlined,
              onChanged: (value) {

                setState(() {
                  _data.changeSettings("darkTheme", value);
                  Provider.of<ThemeProvider>(context, listen: false).toggleTheme(value);
                });
              },
            ),
            const SizedBox(height: 10,),
            
            ExpandedCard(
              title: "IP address & Port",
              description: "Change the IP address and Port of the server",
              icon: Icons.tune_outlined, 
              onPressed: () {
                var address = _data.getSavedServerAddress();
                showServerAddressSettings(context, _data, address, false);
              },
            ),

            const SizedBox(height: 10,),

            ExpandedCard(
              title: "Logout",
              icon: Icons.logout_outlined, 
              onPressed: () => _data.selfDestruct()
            ),
          ],
          )

          
      ),
    );
  }
}
