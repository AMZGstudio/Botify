import 'package:client/utils/theme_provider.dart';
import 'package:flutter/material.dart';
import 'package:flutter_switch/flutter_switch.dart';

class ScriptActivationSwitch extends StatelessWidget {
  final Function(bool) onTap;
  final bool initialValue;
  const ScriptActivationSwitch({super.key, required this.onTap, required this.initialValue});

  @override
  Widget build(BuildContext context) {
    return FlutterSwitch(
      activeColor: primaryColor,
      activeTextFontWeight: FontWeight.bold,
      inactiveTextFontWeight: FontWeight.bold,
      activeTextColor: Colors.white,
      inactiveColor: Colors.white10,
      switchBorder: Border.all(color: Colors.white24, width: 2),
      width: 60.0,
      height: 28.0,
      valueFontSize: 14.0,
      toggleSize: 20.0,
      value: initialValue,
      borderRadius: 20.0,
      padding: 2.0,
      showOnOff: true,
      onToggle: (val) {
        onTap(val);
      }
    );
  }
}