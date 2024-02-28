import 'package:flutter/material.dart';

class ExpandedCard extends StatelessWidget {
  final String title;
  final String? description;
  final IconData? icon;
  final Function()? onPressed;
  final bool? isError;
  const ExpandedCard({super.key, required this.title, this.description, this.icon, this.isError, required this.onPressed});

  @override
  Widget build(BuildContext context) {
    return ListTile(
      dense: true,
        tileColor: Theme.of(context).cardColor,
        leading: icon == null ? null : Icon(icon, size: 26, color: isError == true ? Theme.of(context).colorScheme.error : null),
        title: Text(title, style: Theme.of(context).textTheme.bodyMedium!.copyWith(fontWeight: FontWeight.bold, color: isError == true ? Theme.of(context).colorScheme.error : null),),
        subtitle: (description != null) ? Text(description!, style: Theme.of(context).textTheme.bodySmall) : null,
        trailing: const Icon(Icons.keyboard_arrow_right),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
        onTap: onPressed,
      );
  }
}