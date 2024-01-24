import 'package:client/authenticator.dart';
import 'package:client/objects/shared_data.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

void main() {
  runApp(const MyApp());
}

class MyApp extends StatelessWidget {
  const MyApp({super.key});

  // This widget is the root of your application.
  @override
  Widget build(BuildContext context) {
    return ChangeNotifierProvider(
        create: (context) => SharedData(),
        child: MaterialApp(
          debugShowCheckedModeBanner: false,
          title: 'Botify Client',
          theme: ThemeData(
          textTheme: Theme.of(context).textTheme.apply(
              fontSizeFactor: 0.9,
              fontSizeDelta: 0.0,
            ),
            useMaterial3: true,
            colorScheme: ColorScheme.fromSeed(
                    seedColor: Colors.lightBlue, brightness: Brightness.light)
                .copyWith(primary: Color.fromARGB(255, 63, 152, 75)),
          ),

          darkTheme: ThemeData(
            textTheme: Theme.of(context).textTheme.apply(
              fontSizeFactor: 0.9,
              fontSizeDelta: 0.0,
              bodyColor: Colors.white
            ),
            useMaterial3: true,
            colorScheme: ColorScheme.fromSeed(
                    seedColor: Colors.lightBlue, brightness: Brightness.dark)
                .copyWith(primary: const Color.fromARGB(255, 63, 152, 75)),
          ),
          home: const Authenticator(),
        ));
  }
}
