import 'package:client/auth_pages/login_page.dart';
import 'package:client/auth_pages/signup_page.dart';
import 'package:client/objects/shared_data.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

class AuthPage extends StatefulWidget {
  const AuthPage({super.key});
  @override
  State<AuthPage> createState() => _AuthPageState();
}

class _AuthPageState extends State<AuthPage> {
  
  @override
  Widget build(BuildContext context) {
    final data = Provider.of<SharedData>(context);
    
    switch(data.currentPage) {
      case Pages.signUpPage:    return const SignupPage();
      case Pages.signInPage:    return const LoginPage();
      default: return const Placeholder();
    } 
  }
}