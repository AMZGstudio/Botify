import 'package:client/server_communication/socket_connector.dart';
import 'package:flutter/material.dart';

enum Pages { signInPage, signUpPage, scriptsPage, servicesPage }

class SharedData extends ChangeNotifier {
  String? username;
  String? password;
  SocketConnector socket = SocketConnector();

  Pages _currentPage = Pages.scriptsPage;

  Pages get currentPage => _currentPage;
  set currentPage(Pages currentPage) {
    _currentPage = currentPage;
    notifyListeners();
  }

  bool _isAuthenticated = false;

  bool get isAuthenticated => _isAuthenticated;

  set isAuthenticated(bool value) {
    _isAuthenticated = value;
    notifyListeners();
  }
}
