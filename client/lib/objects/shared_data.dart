

import 'dart:io';

import 'package:client/server_communication/socket_connector.dart';
import 'package:flutter/material.dart';

class SharedData extends ChangeNotifier {
  String? username;
  String? password;
  SocketConnector socket = SocketConnector();

  bool _isAuthenticated = false;

  bool get isAuthenticated => _isAuthenticated;

  set isAuthenticated(bool value) {_isAuthenticated = value; notifyListeners(); }
}