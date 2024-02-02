import 'package:flutter/material.dart';

Future<void> pageLauncher(BuildContext context, Widget homePage) async {
  await showGeneralDialog(
    context: context,
    barrierDismissible: false,
    transitionDuration: const Duration(milliseconds: 300),
    transitionBuilder: (context, animation, secondaryAnimation, child) {

      const begin = Offset(0.0, 1.0);
      const end = Offset.zero;
      const curve = Curves.ease;

      var tween = Tween(begin: begin, end: end).chain(CurveTween(curve: curve));
      return SlideTransition(
        position: animation.drive(tween),
        child: child
        );
    },
    pageBuilder: (context, animation, secondaryAnimation) {
      return Scaffold(
        body: homePage
      );
    },
  );
}