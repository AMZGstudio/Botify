import 'package:flutter/material.dart';

class SettingsCard extends StatelessWidget {
  final String title;
  final String? description;
  final IconData icon;
  final bool initialValue;
  final Function(bool)? onChanged;
  const SettingsCard({super.key, required this.initialValue, required this.title, required this.description, required this.icon, required this.onChanged});

  @override
  Widget build(BuildContext context) {
    return SwitchListTile(
      dense: true,
        value: initialValue,  
        tileColor: Theme.of(context).cardColor,
        secondary: Icon(icon, size: 26,),
        title: Text(title, style: Theme.of(context).textTheme.bodyMedium!.copyWith(fontWeight: FontWeight.bold),),
        subtitle: (description != null) ? Text(description!, style: Theme.of(context).textTheme.bodySmall) : null,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
        onChanged: onChanged,
      );
  }
}