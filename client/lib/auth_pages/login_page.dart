import 'package:client/server_communication/serialization.dart';
import 'package:client/shared_data.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
class LoginPage extends StatefulWidget {
  const LoginPage({Key? key}) : super(key: key);

  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  final TextEditingController _usernameController = TextEditingController();
  final TextEditingController _passwordController = TextEditingController();


  void login(SharedData data, String username, String password) async {
    print('Logging in with username: $username and password: $password');

    data.socket.send(Serialization.serializeMessage(createLoginPacket(username, password)));
    var lengthBytes = await data.socket.recv(4);
    var length = Serialization.deserializeLength(lengthBytes);
    
    var messageBytes = await data.socket.recv(length);
    var message = Serialization.deserializeMessage(messageBytes);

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
        title: Center(child: Text('Botify')),
      ),
      body: Padding(
        padding: EdgeInsets.all(20.0),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TextFormField(
              controller: _usernameController,
              decoration: InputDecoration(
                labelText: 'Username',
                border: OutlineInputBorder(),
              ),
            ),
            SizedBox(height: 20.0),
            TextFormField(
              controller: _passwordController,
              obscureText: true,
              decoration: InputDecoration(
                labelText: 'Password',
                border: OutlineInputBorder(),
              ),
            ),
            SizedBox(height: 20.0),
            ElevatedButton(
              onPressed: () {
                String username = _usernameController.text;
                String password = _passwordController.text;
                login(data, username, password);
              },
              child: Text('Login'),
            ),
          ],
        ),
      ),
    );
  }
}
