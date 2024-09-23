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

class LoginPage extends StatefulWidget {
  const LoginPage({Key? key}) : super(key: key);

  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  final TextEditingController _usernameController = TextEditingController();
  final TextEditingController _passwordController = TextEditingController();
  final OverlayPortalController portalController = OverlayPortalController();

  SharedData _data = SharedData();
  String? _error;
  bool _isLoading = false;
  bool _rememberMe = false;
    
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      loadPrefs();
    });
  }

  void loadPrefs() async {
    bool rememberMe = await SharedPreferencesWrapper.getBool("rememberMe", defaultValue: false);
    if (rememberMe) {
      String? username = await SharedPreferencesWrapper.getString("username");
      String? password = await SharedPreferencesWrapper.getString("password");
      if (username != null) _usernameController.text = username;
      if (password != null) _passwordController.text = password;

      if (username != null && password != null) {
        login(username, password);
      }
    }
  }

  void savePrefs() async {
    SharedPreferencesWrapper.setValue("rememberMe", _rememberMe);
    
    if (_rememberMe) {
      SharedPreferencesWrapper.setValue("username", _usernameController.text);
      SharedPreferencesWrapper.setValue("password", _passwordController.text);
    }
  }

  Widget textOptions() {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children:
      [
        Container(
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
        )),

        if (_isLoading)
        LinearProgressIndicator(
          minHeight: 3,
          borderRadius: BorderRadius.circular(4),
          backgroundColor: Colors.transparent)
      ]
    );
  }
  
  Future<void> login(String username, String password) async {
    setState(() { _isLoading = true; _error = null; });

    await _data.connectToServer();
    
    if (!_data.isConnectedToServer) {
      setState(() => _error = "Failed to connect to server!");
      debugPrint("Can't log in, not connected to server");
      return;
    }
  
    debugPrint('Logging in with username: $username and password: $password');
    Packet? response = await _data.connector.sendPacket(createLoginPacket(username, password));
    
    if (response == null) {
      setState(() => _error = "Failed to send request");
      setState(() => _isLoading = false);
      debugPrint("Failed to send http request packet");
      return;
    }

    if (response.code == Code.success.index) {
      _data.isAuthenticated = true;
      _data.currentPage = Pages.scriptsPage;
      HttpConnector.token = response.data['token'];
      Fetch.fetchAll(_data);
      savePrefs();

    } else {
      if (mounted) setState(() => _error = response.data["message"]);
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

            Center(child: Text("Botify Login",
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
                await login(username, password);
              },
              
              child: const SizedBox(
                    height: 30.0,
                    child: Center(
                      child: Text('Login')
                    ),
                    //width: 30.0,
                  ),
            ),

            const SizedBox(height: 16.0),

            if (_error != null) 
            Center(child: Text(_error!, style: TextStyle(color: Theme.of(context).colorScheme.error),)),

            const SizedBox(height: 16.0),

            Center(child: Text.rich(
            TextSpan(
              text: "Forgot your password?",

              recognizer: TapGestureRecognizer()
                ..onTap = () => setState(() => _data.currentPage = Pages.signUpPage),
              
              style: Theme.of(context).textTheme.bodySmall,
            ),

            
            )),
            
          ],
        ),
      ),
        )
    ))));
  }
}

