import 'package:client/auth_pages/auth_page.dart';
import 'package:client/auth_pages/login_page.dart';
import 'package:client/home_pages/home.dart';
import 'package:client/objects/shared_data.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

class Authenticator extends StatefulWidget {
  const Authenticator({super.key});

  @override
  State<Authenticator> createState() => _AuthenticatorState();
}

class _AuthenticatorState extends State<Authenticator> {
  void connectToServer(SharedData data) async {
    data.socket.connect();
  }

  @override
  Widget build(BuildContext context) {
    final data = Provider.of<SharedData>(context);
    if (!data.isAuthenticated) {
      connectToServer(data);
    }

    if (data.isAuthenticated) {
      return const MyHomePage();
    } else {
      return const AuthPage();
    }
  }
}
