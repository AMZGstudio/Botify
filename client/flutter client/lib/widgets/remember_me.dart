import 'package:flutter/material.dart';

class RememberMeWidget extends StatelessWidget {
  final Function(bool) onTap;
  final bool initialValue;
  const RememberMeWidget({super.key, required this.initialValue, required this.onTap});

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        InkWell(
          borderRadius: BorderRadius.circular(5), // Adjust the value as needed

          child: Row(mainAxisAlignment: MainAxisAlignment.start, mainAxisSize: MainAxisSize.min,
          children: [
            Checkbox(splashRadius: 0, value: initialValue, onChanged: (bool? value) => onTap(value ?? false)),
            Text("Remember me",style: Theme.of(context).textTheme.bodySmall),
            const SizedBox(width: 10,)
          ]),
          onTap:() {
            onTap(!initialValue);
          },
        ),
        const Spacer(),
      ],
    );
  }
}