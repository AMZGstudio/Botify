import 'package:client/authenticator.dart';
import 'package:client/objects/shared_data.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:provider/provider.dart';
import 'package:client/utils/theme_provider.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  final sharedData = SharedData();
  sharedData.initalizeData();

  
  SystemChrome.setSystemUIOverlayStyle(const SystemUiOverlayStyle(
  systemNavigationBarColor: Colors.transparent,
  statusBarColor: Colors.transparent,));
  
  SystemChrome.setEnabledSystemUIMode(SystemUiMode.edgeToEdge );
  
  if (kReleaseMode) {
    debugPrint = (String? message, {int? wrapWidth}) {};
  }
  
  runApp(MyApp(sharedData: sharedData));
}

class MyApp extends StatelessWidget {
  final SharedData sharedData;

  const MyApp({Key? key, required this.sharedData}) : super(key: key);

  
  // This widget is the root of your application.
  @override
  Widget build(BuildContext context) {
    return MultiProvider(
      providers: [
        ChangeNotifierProvider(create: (context) => sharedData),
        ChangeNotifierProvider(create: (context) => ThemeProvider()),
      ],
      child: Consumer2<SharedData, ThemeProvider>(
        builder: (context, sharedData, themeProvider, child) {
          return MaterialApp(
            debugShowCheckedModeBanner: false,
            title: 'Botify Client',
            theme: Provider.of<ThemeProvider>(context).themeData,
            home: const Authenticator(),
          );
        },
      ),
    );
  }
}
