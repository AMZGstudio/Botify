import 'package:client/objects/script.dart';
import 'package:client/objects/service.dart';
import 'package:client/server_communication/socket_connector.dart';
import 'package:client/utils/fetches.dart';
import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'dart:async';

import 'package:shared_preferences_wrapper/shared_preferences_wrapper.dart';

enum Pages {
  scriptsPage,
  servicesPage,
  guidePage,
  settingsPage,
  signInPage,
  signUpPage
}

class SharedData extends ChangeNotifier {
  String? username;
  String? password;

  List<Script>? _scripts;
  List<MyService>? _services;

  bool isConnectedToServer = false;
  bool _isAuthenticated = false;

  SocketConnector socket = SocketConnector();

  Pages _currentPage = Pages.signInPage;

  StreamController<bool> _isSystemTheme = StreamController();
  StreamController<bool> get isSystemTheme => _isSystemTheme;

  void initalizeData() async {
    debugPrint("loading settings...");
    if (await SharedPreferencesWrapper.keyExists("settings")) {
      var value = await SharedPreferencesWrapper.getMap("settings");

      _settings = {};
      if (value != null) {
        _settings = value;
      }

      notifyListeners();
    }
  }

  set isSystemTheme(StreamController<bool> value) {
    _isSystemTheme = value;
    notifyListeners();
  }

  Map<String, dynamic> _settings = {
    'darkTheme': true,
    "ip": "127.0.0.1",
    "port": "8080",
    // Add more settings if needed
  };

  Pages get currentPage => _currentPage;
  bool get isAuthenticated => _isAuthenticated;
  List<Script>? get scripts => _scripts;
  List<MyService>? get services => _services;

  set scripts(List<Script>? scripts) {
    _scripts = scripts;
    notifyListeners();
  }

  set services(List<MyService>? services) {
    _services = services;
    notifyListeners();
  }

  void changeSettings(String key, dynamic value) {
    _settings[key] = value;
    SharedPreferencesWrapper.addMap("settings", _settings);
    debugPrint("saving settings");
    notifyListeners();
  }

  dynamic getSetting(String key, dynamic defValue) {
    dynamic value = _settings[key];
    if (value == null) {
      return defValue;
    }
    return value;
  }

  (String?, int?) getSavedIPAddress() {
    String? ip = getSetting("ip", null);
    var port = getSetting("port", null);
    int? portNew;

    if (port != null) {
      if (port.runtimeType == String) {
        portNew = int.parse(port);
      }
      if (port.runtimeType == int) {
        portNew = port;
      }
    }

    return (ip, portNew);
  }

  set isAuthenticated(bool value) {
    _isAuthenticated = value;
    notifyListeners();
  }

  set currentPage(Pages currentPage) {
    _currentPage = currentPage;
    notifyListeners();
  }

  forceNotifyListeners() => notifyListeners();

  Future<void> connectToServer() async {
    await socket.close();
    socket = SocketConnector();
    var (ip, port) = getSavedIPAddress();
    isConnectedToServer = await socket.connect(ip ?? "127.0.0.1", port ?? 8080);
  }

  void selfDestruct() async {
    // remove all saved preferences
    SharedPreferencesWrapper.removeAtKey("rememberMe");
    SharedPreferencesWrapper.removeAtKey("username");
    SharedPreferencesWrapper.removeAtKey("password");
    
    // technically we don't need to close it, because when we use the socket again
    // we will close it. Although I'm doing it here again just in case.
    socket.close();

    username = null;
    password = null;
    _scripts = null;
    _services = null;
    _isAuthenticated = false;
    isConnectedToServer = false;
    _currentPage = Pages.signInPage;
    Fetch.reset();
    notifyListeners();
  }
}

showError() {}
