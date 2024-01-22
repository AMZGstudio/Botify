import 'package:client/authenticator.dart';
import 'package:client/home_pages/home.dart';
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
        useMaterial3: false,
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.lightBlue, brightness: Brightness.light).copyWith(primary: const Color.fromARGB(255, 234, 190, 57)),

      ),
      darkTheme: ThemeData(
        useMaterial3: true,
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.lightBlue, brightness: Brightness.dark).copyWith(primary: const Color.fromARGB(255, 234, 190, 57)),

      ),
      home: const Authenticator(),
    )
    );
  }
}
