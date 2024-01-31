
import 'package:client/server_communication/serialization.dart';
import 'package:client/objects/shared_data.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

class SignupPage extends StatefulWidget {
  const SignupPage({Key? key}) : super(key: key);

  @override
  State<SignupPage> createState() => _SignupPageState();
}

class _SignupPageState extends State<SignupPage> {
  final TextEditingController _usernameController = TextEditingController();
  final TextEditingController _passwordController = TextEditingController();

  void login(SharedData data, String username, String password) async {
    print('Logging in with username: $username and password: $password');

    data.socket.send(
        Serialization.serializeMessage(createLoginPacket(username, password)));
    var message = await data.socket.recvPacket();

    print(message.code);
    print(message.data);

    if (message.data["confirmed"] as bool) {
      data.isAuthenticated = true;
    }
  }

  @override
  Widget build(BuildContext context) {
    final data = Provider.of<SharedData>(context);

    return Scaffold(
      appBar: AppBar(
        title: const Center(child: Text('Botify')),
      ),
      body: Padding(
        padding: const EdgeInsets.all(20.0),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TextFormField(
              controller: _usernameController,
              decoration: const InputDecoration(
                labelText: 'Username',
                border: OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 20.0),
            TextFormField(
              controller: _passwordController,
              obscureText: true,
              decoration: const InputDecoration(
                labelText: 'Password',
                border: OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 20.0),
            ElevatedButton(
              onPressed: () {
                String username = _usernameController.text;
                String password = _passwordController.text;
                login(data, username, password);
              },
              child: const Text('Login'),
            ),
          ],
        ),
      ),
    );
  }
}
