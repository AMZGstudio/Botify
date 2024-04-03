import 'package:flutter/material.dart';

const Color primaryColor = const Color.fromARGB(255, 63, 152, 75);

class ThemeProvider with ChangeNotifier {
  ThemeData _themeData;
  
  ThemeProvider() : _themeData = getTheme(true); // Default to dark mode
  
  ThemeData get themeData => _themeData;

  set themeData(ThemeData newThemeData) {
    _themeData = newThemeData;
    notifyListeners();
  }

  void toggleTheme(bool dark) {
    _themeData = getTheme(dark);
    notifyListeners();
  }

  static Color codeEditorBackgroundColor = const Color.fromARGB(255, 16, 19, 22);

  static ThemeData getTheme(bool dark) {
    const textThemes = TextTheme(
      displayLarge: TextStyle(fontSize: 40, fontWeight: FontWeight.w800),
      bodyLarge: TextStyle(fontSize: 18.0),
      bodyMedium: TextStyle(fontSize: 16.0),
      bodySmall: TextStyle(fontSize: 14.0),
    );

    Color darkCardColor = codeEditorBackgroundColor;
    Color lightCardColor = const Color.fromARGB(255, 234, 234, 236);

    return ThemeData(
      brightness: dark ? Brightness.dark : Brightness.light,
      useMaterial3: true,
      textTheme: textThemes.apply(
          //fontSizeFactor: 0.5,
          //fontSizeDelta: 0.0,
          bodyColor: dark ? Colors.white : Colors.black),
      
      
      cardColor: dark ? darkCardColor : lightCardColor,
      colorScheme: ColorScheme.fromSeed(
              seedColor: Colors.green,
              brightness: dark ? Brightness.dark : Brightness.light)
          .copyWith(
        primary: primaryColor,
        background: dark ? Colors.black : null,
        surface: dark ? Colors.black : null,
      ),
    );
  }
}
