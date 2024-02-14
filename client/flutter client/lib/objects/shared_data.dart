import 'package:client/objects/script.dart';
import 'package:client/objects/service.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:client/server_communication/socket_connector.dart';
import 'package:flutter/material.dart';
import 'dart:async';

enum Pages { signInPage, signUpPage, scriptsPage, servicesPage, guidePage, settingsPage }

class SharedData extends ChangeNotifier {
  String? username;
  String? password;

  List<Script>? _scripts;
  List<MyService>? _services;

  bool isConnectedToServer = false;
  bool _isAuthenticated = false;

  bool fetch = true;
  SocketConnector socket = SocketConnector();

  Pages _currentPage = Pages.signInPage;

  StreamController<bool> _isSystemTheme = StreamController();

  StreamController<bool> get isSystemTheme => _isSystemTheme;

  set isSystemTheme(StreamController<bool> value) {
    _isSystemTheme = value;
    notifyListeners();
  }

  Map<String, bool> settings = {
    'system theme': true,
    // Add more settings if needed
  };

  Pages get currentPage => _currentPage;
  set currentPage(Pages currentPage) {
    _currentPage = currentPage;
    notifyListeners();
  }

  bool             isLoading = false;
  List<Script>?    get scripts => _scripts;
  List<MyService>? get services => _services;
  bool get isAuthenticated => _isAuthenticated;

  set scripts(List<Script>? scripts) {
    _scripts = scripts;
    notifyListeners();
  }

  set services(List<MyService>? services) {
    _services = services;
    notifyListeners();
  }

  set isAuthenticated(bool value) {
    _isAuthenticated = value;
    notifyListeners();
  }

  forceNotifyListeners() => notifyListeners();

  Future<void> connectToServer() async {
    await socket.close();
    socket = SocketConnector();
    isConnectedToServer = await socket.connect();
  }

  void loadScripts() async {
    isLoading = true; notifyListeners();

    var bytes = Serialization.serializeMessage(createGetAllScriptsPacket());
    socket.send(bytes);

    var packet = await socket.recvPacket();
    print(packet.code);

    scripts = [];

    if (packet.data['scripts'] != null) {
      for (var packet in packet.data['scripts']) {
        scripts!.add(Script(
            code: packet['code'],
            name: packet['name'],
            id: packet['id'],
            isRunning: true, // TODO
            description: packet['description']));
        print(packet);
      }
    }
    isLoading = false; notifyListeners();
  }

  void loadServices() async {
    var bytes = Serialization.serializeMessage(createGetAllServicesPacket());
    socket.send(bytes);

    var packet = await socket.recvPacket();
    print(packet.code);
    print(packet.data);

    services = [];
    if (packet.data['services'] != null) {
      for (var packet in packet.data['services']) {
        services!.add(MyService(
          id: packet['id'],
          ip: packet['ip'],
          port: packet['port'],
          name: packet['name'],
          userId: packet['uid'],
          connectionCode: packet['connectionCode'],
        ));
        print(packet);
      }
    }
  }

  void selfDestruct() async {
    // technically we don't need to close it, because when we use the socket again
    // we will close it. Although I'm doing it here again just in case.
    socket.close();

    username = null;
    password = null;
    _scripts = null;
    _services = null;
    isConnectedToServer = false;
    _isAuthenticated = false;
    fetch = true;
    _currentPage = Pages.signInPage;
    notifyListeners();
  }
}

showError() {}
