import 'package:client/server_communication/serialization.dart';
import 'package:client/objects/shared_data.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';

class SignupPage extends StatefulWidget {
  const SignupPage({Key? key}) : super(key: key);

  @override
  State<SignupPage> createState() => _SignupPageState();
}

class _SignupPageState extends State<SignupPage> {
  final TextEditingController _usernameController = TextEditingController();
  final TextEditingController _passwordController = TextEditingController();
  SharedData _data = SharedData();

  final Future<SharedPreferences> _prefs = SharedPreferences.getInstance();

  Widget textOptions() {
    return Container(
        height: 93,
        alignment: Alignment.center,
        child: Text.rich(
          TextSpan(
            text: "Already have an account? Login",
            recognizer: TapGestureRecognizer()
              ..onTap =
                  () => setState(() => _data.currentPage = Pages.signInPage),
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ));
  }

  Future<void> signup(SharedData data, String username, String password) async {
    await data.connectToServer();

    if (data.isConnectedToServer) {
      print('Signing up with username: $username and password: $password');

      data.socket.send(Serialization.serializeMessage(
          createSignupPacket(username, password)));
      var message = await data.socket.recvPacket();

      print(message.code);
      print(message.data);

      if (message.code == Code.success.index) {
        data.isAuthenticated = true;
        _data.currentPage = Pages.scriptsPage;

        final SharedPreferences prefs = await _prefs;

        await prefs.setString('username', username);
        await prefs.setString('password', password);
      }
    } else {
      setState(() {
        //_error = "Failed to connect to server!";
      });
      print("Can't sign up, not connected to server");
    }
  }

  @override
  Widget build(BuildContext context) {
    _data = Provider.of<SharedData>(context);

    return Scaffold(
        bottomNavigationBar: textOptions(),
        body: SingleChildScrollView(
            child: Center(
                child: Container(
                    constraints: const BoxConstraints(maxWidth: 600),
                    child: Padding(
                      padding: const EdgeInsets.all(16.0),
                      child: Padding(
                        padding: const EdgeInsets.all(20.0),
                        child: Column(
                          mainAxisAlignment: MainAxisAlignment.center,
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            const SizedBox(height: 50.0),
                            Center(
                                child: Text("Botify Register",
                                    style: Theme.of(context)
                                        .textTheme
                                        .displayLarge
                                        ?.copyWith(
                                            fontWeight: FontWeight.w900,
                                            fontFamily: GoogleFonts.kanit()
                                                .fontFamily))),
                            const SizedBox(height: 50.0),
                            TextFormField(
                              style: Theme.of(context).textTheme.bodySmall,
                              controller: _usernameController,
                              decoration: InputDecoration(
                                labelText: 'Username',
                                labelStyle:
                                    Theme.of(context).textTheme.bodySmall,
                                border: const OutlineInputBorder(),
                              ),
                            ),
                            const SizedBox(height: 20.0),
                            TextFormField(
                              style: Theme.of(context).textTheme.bodySmall,
                              controller: _passwordController,
                              obscureText: true,
                              decoration: InputDecoration(
                                labelStyle:
                                    Theme.of(context).textTheme.bodySmall,
                                labelText: 'Password',
                                border: const OutlineInputBorder(),
                              ),
                            ),
                            const SizedBox(height: 30.0),
                            ElevatedButton(
                              style: ElevatedButton.styleFrom(
                                backgroundColor:
                                    const Color.fromARGB(255, 36, 62, 35),
                                foregroundColor: Theme.of(context)
                                    .textTheme
                                    .bodyMedium!
                                    .color,
                                shape: RoundedRectangleBorder(
                                  borderRadius: BorderRadius.circular(
                                      10.0), // Adjust border radius
                                ),
                              ),
                              onPressed: () async {
                                String username = _usernameController.text;
                                String password = _passwordController.text;
                                await signup(_data, username, password);
                              },
                              child: const Text('Register'),
                            ),
                            const SizedBox(height: 16.0),
                          ],
                        ),
                      ),
                    )))));
  }
}
