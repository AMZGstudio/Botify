import 'package:client/server_communication/http_connector.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/utils/fetches.dart';
import 'package:client/widgets/ip_input.dart';
import 'package:client/widgets/remember_me.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences_wrapper/shared_preferences_wrapper.dart';

class SignupPage extends StatefulWidget {
  const SignupPage({Key? key}) : super(key: key);

  @override
  State<SignupPage> createState() => _SignupPageState();
}

class _SignupPageState extends State<SignupPage> {
  final TextEditingController _usernameController = TextEditingController();
  final TextEditingController _passwordController = TextEditingController();
  SharedData _data = SharedData();
  bool _rememberMe = false;
  bool _isLoading = false;
  String? _error;

  Widget textOptions() {
    
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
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
            )),

        if (_isLoading)
        LinearProgressIndicator(
          minHeight: 3,
          borderRadius: BorderRadius.circular(4),
          backgroundColor: Colors.transparent)
      
      ]
    );
  }
  
  
  void savePrefs() async {
    SharedPreferencesWrapper.setValue("rememberMe", _rememberMe);
    
    if (_rememberMe) {
      SharedPreferencesWrapper.setValue("username", _usernameController.text);
      SharedPreferencesWrapper.setValue("password", _passwordController.text);
    }
  }
  
  Future<void> signup(String username, String password) async {
    setState(() {_error = null; _isLoading = true;});

    await _data.connectToServer();
    
    if (_data.isConnectedToServer) {
      debugPrint('Signing up with username: $username and password: $password');
      
      var message = await _data.connector.sendPacket(
          createSignupPacket(username, password)) ?? Packet(-1, {});
      
      if (message.code == Code.success.index) {
        _data.isAuthenticated = true;
        HttpConnector.token = message.data['token'];
        _data.currentPage = Pages.scriptsPage;
        Fetch.fetchAll(_data);
        savePrefs();
      }
    } else {
      setState(() {
        _error = "Failed to connect to server!";
      });
      debugPrint("Can't sign up, not connected to server");
    }
    setState(() => _isLoading = false);
  }

  @override
  Widget build(BuildContext context) {
    _data = Provider.of<SharedData>(context);

    return Scaffold(
      appBar: AppBar(actions: [
        IconButton(
          onPressed: () {
            var address = _data.getSavedServerAddress();
            showServerAddressSettings(context, _data, address, true);

          },
          icon: const Icon(Icons.settings),
        ),
      ],),
      bottomNavigationBar: textOptions(),
      body: SingleChildScrollView(child: 
        Center(child: Container(constraints: const BoxConstraints(maxWidth: 600), child: Padding(
          padding: const EdgeInsets.all(16.0),
          child: Padding(
        padding: const EdgeInsets.all(20.0),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const SizedBox(height: 50.0),

            Center(child: Text("Botify Register",
                  style: Theme.of(context).textTheme.displayLarge?.copyWith(
                      fontWeight: FontWeight.w900,
                      fontFamily: GoogleFonts.kanit().fontFamily))),

            const SizedBox(height: 50.0),

            TextFormField(
              style: Theme.of(context).textTheme.bodySmall,
              controller: _usernameController,
              decoration: InputDecoration(
                labelText: 'Username',
                labelStyle: Theme.of(context).textTheme.bodySmall,
                border: const OutlineInputBorder(),
              ),
            ),

            const SizedBox(height: 20.0),

            TextFormField(
              
              style: Theme.of(context).textTheme.bodySmall,
              controller: _passwordController,
              obscureText: true,
              decoration: InputDecoration(
                labelStyle: Theme.of(context).textTheme.bodySmall,
                labelText: 'Password',
                border: const OutlineInputBorder(),
              ),
            ),
            
            const SizedBox(height: 10.0),

            RememberMeWidget(initialValue: _rememberMe, onTap: (value) { setState(() => _rememberMe = value); }),
            const SizedBox(height: 10.0),

            ElevatedButton(
              style: ElevatedButton.styleFrom(
                backgroundColor: const Color.fromARGB(255, 36, 62, 35),
                foregroundColor: Theme.of(context).textTheme.bodyMedium!.color,
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(10.0), // Adjust border radius
                ),
              ),
              onPressed: () async {
                String username = _usernameController.text;
                String password = _passwordController.text;
                await signup(username, password);
              },
              child: const Text('Register'),
            ),
            const SizedBox(height: 16.0),
            
            if (_error != null) 
            Center(child: Text(_error!, style: TextStyle(color: Theme.of(context).colorScheme.error),)),

            const SizedBox(height: 16.0),

          ],
        ),
      ),
        )
    ))));
  }
}
