import 'package:client/authenticator.dart';
import 'package:client/objects/shared_data.dart';
import 'package:flutter/material.dart';
import 'dart:async';
import 'package:provider/provider.dart';
import 'package:client/settings_page/settings.dart';

StreamController<bool> isLightTheme = StreamController();

void main() {
  runApp(const MyApp());
}

class MyApp extends StatelessWidget {
  const MyApp({super.key});

  ThemeData getTheme(bool dark, context) {
    const textThemes = TextTheme(
      displayLarge: TextStyle(fontSize: 40, fontWeight: FontWeight.w800),
      bodyLarge: TextStyle(fontSize: 18.0),
      bodyMedium: TextStyle(fontSize: 16.0),
      bodySmall: TextStyle(fontSize: 14.0),
    );

    Color darkCardColor = const Color.fromARGB(255, 16, 19, 22);
    Color lightCardColor = const Color.fromARGB(255, 234, 234, 236);

    return ThemeData(
      brightness: dark ? Brightness.dark : Brightness.light,
      useMaterial3: true,
      textTheme: textThemes.apply(
          //fontSizeFactor: 1,
          //fontSizeDelta: 0.0,
          bodyColor: dark ? Colors.white : null),
      cardColor: dark ? darkCardColor : lightCardColor,
      colorScheme: ColorScheme.fromSeed(
              seedColor: Colors.green,
              brightness: dark ? Brightness.dark : Brightness.light)
          .copyWith(
        primary: const Color.fromARGB(255, 63, 152, 75),
        background: dark ? Colors.black : null,
        surface: dark ? Colors.black : null,
      ),
    );
  }

  // This widget is the root of your application.
  @override
  Widget build(BuildContext context) {
    return ChangeNotifierProvider(
      create: (context) => SharedData(),
      child: StreamBuilder<bool>(
          initialData: true,
          stream: isLightTheme.stream,
          builder: (context, snapshot) {
            return MaterialApp(
              debugShowCheckedModeBanner: false,
              title: 'Botify Client',
              theme: getTheme(false, context),
              darkTheme: getTheme(true, context),
              themeMode: ThemeMode.system,
              home: const Authenticator(),
            );
          }),
    );
  }
}
