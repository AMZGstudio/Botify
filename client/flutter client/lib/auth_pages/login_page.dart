import 'package:client/server_communication/serialization.dart';
import 'package:client/objects/shared_data.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';

class LoginPage extends StatefulWidget {
  const LoginPage({Key? key}) : super(key: key);

  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  final TextEditingController _usernameController = TextEditingController();
  final TextEditingController _passwordController = TextEditingController();
  SharedData _data = SharedData();
  String? _error;
  bool _isLoading = false;
  final Future<SharedPreferences> _prefs = SharedPreferences.getInstance();
  late Future<String> _username;
  late Future<String> _password;

  Widget textOptions() {
    return Container(
        height: 93,
        alignment: Alignment.center,
        child: Text.rich(
          TextSpan(
            text: "Don't have an account? Register",
            recognizer: TapGestureRecognizer()
              ..onTap =
                  () => setState(() => _data.currentPage = Pages.signUpPage),
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ));
  }

  Future<void> login(SharedData data, String username, String password) async {
    setState(() {
      _isLoading = true;
    });
    await data.connectToServer();

    if (data.isConnectedToServer) {
      print('Logging in with username: $username and password: $password');
      data.socket.send(Serialization.serializeMessage(
          createLoginPacket(username, password)));
      var message = await data.socket.recvPacket();

      print(message.code);
      print(message.data);

      if (message.code == Code.success.index) {
        data.isAuthenticated = true;
        _data.currentPage = Pages.scriptsPage;
        final SharedPreferences prefs = await _prefs;

        await prefs.setString('username', username);
        await prefs.setString('password', password);
      } else {
        setState(() {
          _error = message.data["message"];
        });
      }
    } else {
      setState(() {
        _error = "Failed to connect to server!";
      });
      print("Can't log in, not connected to server");
    }
    setState(() {
      _isLoading = false;
    });
  }

  @override
  Widget build(BuildContext context) {
    _data = Provider.of<SharedData>(context);

    // try to log in with saved credentials
    _username = _prefs.then((SharedPreferences prefs) {
      return (prefs.getString('username') ?? '');
    });
    _password = _prefs.then((SharedPreferences prefs) {
      return (prefs.getString('password') ?? '');
    });

    // if the user has saved credentials, log in with them
    _username.then((String username) {
      if (username.isNotEmpty) {
        _usernameController.text = username;
        _password.then((String password) {
          if (password.isNotEmpty) {
            _passwordController.text = password;
            login(_data, username, password);
          }
        });
      }
    });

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
                                child: Text("Botify Login",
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
                            const SizedBox(height: 15.0),
                            if (_error != null)
                              Center(
                                  child: Text(
                                _error!,
                                style: TextStyle(
                                    color: Theme.of(context).colorScheme.error),
                              )),
                            const SizedBox(height: 15.0),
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
                                await login(_data, username, password);
                              },
                              child: SizedBox(
                                child: Center(
                                    child: _isLoading
                                        ? CircularProgressIndicator()
                                        : const Text('Login')),
                                height: 30.0,
                                //width: 30.0,
                              ),
                            ),
                            const SizedBox(height: 16.0),
                            Center(
                                child: Text.rich(
                              TextSpan(
                                text: "Forgot your password?",
                                recognizer: TapGestureRecognizer()
                                  ..onTap = () => setState(() =>
                                      _data.currentPage = Pages.signUpPage),
                                style: Theme.of(context).textTheme.bodySmall,
                              ),
                            )),
                          ],
                        ),
                      ),
                    )))));
  }
}
