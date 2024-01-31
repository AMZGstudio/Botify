import 'package:client/server_communication/serialization.dart';
import 'package:client/objects/shared_data.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:provider/provider.dart';

class LoginPage extends StatefulWidget {
  const LoginPage({Key? key}) : super(key: key);

  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  final TextEditingController _usernameController = TextEditingController();
  final TextEditingController _passwordController = TextEditingController();
  SharedData _data = SharedData();
  
  Widget textOptions()
  {
    return Container(
      height: 93,
      alignment: Alignment.center,
      child: Text.rich(
        TextSpan(
          children: [
            TextSpan(
              text: 'Register',

              recognizer: TapGestureRecognizer()
                ..onTap = () => setState(() => _data.currentPage = Pages.signInPage),
              
              style: Theme.of(context).textTheme.bodySmall!.copyWith(decoration: TextDecoration.underline),
            ),

            TextSpan(text: ' • ', style: Theme.of(context).textTheme.bodySmall!.copyWith(decoration: TextDecoration.underline)),

            TextSpan(
              text: 'Forgot password',
              style: Theme.of(context).textTheme.bodySmall!.copyWith(decoration: TextDecoration.underline),

              recognizer: TapGestureRecognizer()
                ..onTap = () async {
                  print("Reset password");
                },
            ),

          ],
        )
      ),
    );
  }
  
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
    _data = Provider.of<SharedData>(context);

    return Scaffold(
      appBar: AppBar(
        toolbarHeight: 100,
        title: Center(child: Text("Botify Login",
                  style: Theme.of(context).textTheme.headlineLarge?.copyWith(
                      fontWeight: FontWeight.w900,
                      fontFamily: GoogleFonts.kanit().fontFamily))),
      ),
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
            const SizedBox(height: 16.0),

            TextFormField(
              style: Theme.of(context).textTheme.bodySmall,
              controller: _usernameController,
              decoration: InputDecoration(
                labelText: 'Username',
                labelStyle: Theme.of(context).textTheme.bodySmall,
                border: OutlineInputBorder(),
              ),
            ),

            const SizedBox(height: 16.0),

            TextFormField(
              
              style: Theme.of(context).textTheme.bodySmall,
              controller: _passwordController,
              obscureText: true,
              decoration: InputDecoration(
                labelStyle: Theme.of(context).textTheme.bodySmall,
                labelText: 'Password',
                border: OutlineInputBorder(),
              ),
            ),

            const SizedBox(height: 30.0),

            ElevatedButton(
              style: ElevatedButton.styleFrom(
                backgroundColor: Color.fromARGB(255, 36, 62, 35),
                foregroundColor: Theme.of(context).textTheme.bodyMedium!.color,
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(10.0), // Adjust border radius
                ),
              ),
              onPressed: () {
                String username = _usernameController.text;
                String password = _passwordController.text;
                login(_data, username, password);
              },
              child: const Text('Login'),
            ),
          ],
        ),
      ),
        )
    ))));
  }
}


/*

import 'package:flutter/material.dart';
import 'package:flutter/gestures.dart';
import 'package:ytapp/assistant%20classes/firebase_auth.dart';
import 'package:ytapp/assistant%20classes/firebase_db.dart';
import 'package:ytapp/objects/my_user.dart';

import 'package:ytapp/objects/global_data.dart';
import 'package:provider/provider.dart';
import 'package:ytapp/shared/constants.dart';
import 'package:ytapp/assistant%20classes/saved_data.dart';
import 'package:ytapp/widgets/selector_dialog.dart';
import 'package:ytapp/widgets/text_box.dart';

class SignInPage extends StatefulWidget {
    const SignInPage({super.key});

  @override
  State<SignInPage> createState() => _SignInPageState();
}

class _SignInPageState extends State<SignInPage> {
  final TextEditingController _emailController = TextEditingController();
  final TextEditingController _passwordController = TextEditingController();
  
  final _formKey = GlobalKey<FormState>();
  
  final AuthService _auth = AuthService();
  GlobalData _data = GlobalData();

  bool _rememberMe = false;
  bool loading = false;

  void _onClick(bool? value) async {
    setState(() => _rememberMe = value ?? false);
  }

  Future<void> _load() async {
    String uid = '';
    SavedPreferences sp = await SavedData.loadPreferences();

    setState(() {
      _rememberMe = sp.remb;
      _emailController.text = sp.mail;
      _passwordController.text = sp.pass;
      uid = sp.uid;
    });

    if (_rememberMe && _emailController.text.isNotEmpty && _passwordController.text.isNotEmpty) {
      userSignIn();
    }
    else if (_rememberMe && uid == guestUID) {
      guestSignIn();
    }
  }
  
  // this is the function first used when "Login as guest" is pressed
  // it will save some default settings. The other function will be used
  // when automatically signing in.
  void guestRegister(int grade)
  {    
    _data.user = MyUser(uid: guestUID, role: Role.guest, signedIn: true);
    _data.user.grade = grade;
      
    // the guest account will be saved regardless of if they want to
    SavedData.saveUserPreferences(
      SavedPreferences(pass: "", mail: "", uid: _data.user.uid, remb: true)
    );

    SavedData.saveUserSettings(
      SavedSettings(includeSharedSchedule: true, showTeacherView: false, use24Clock: false, grade: grade, receiveNotifications: false)
    );

    _data.noError();
    _data.fetchAll = true;
    _data.goDefaultHomePage(); 
  }

  void guestSignIn() async
  {
    SavedPreferences sp = await SavedData.loadPreferences();
    _data.user = MyUser(uid: sp.uid, signedIn: true, role: Role.guest);
    _data.fetchAll = true;
    
    _data.noError();
    _data.goDefaultHomePage(); 
  }

  void userSignIn() async
  {
    setState(() => loading = true);
    MyUser? user = await _auth.signInWithEmailAndPassword(_emailController.text, _passwordController.text);

    if (user == null) {
      _data.errorMessage = _auth.lastError; 
      SavedData.clear();
    }
    else {
      setState(() => _data.user = user); 
      _data.noError(); 
      DatabaseService.setLastSignInTime(user);
      DatabaseService.updateScheduleAfterElapsedWeek();

      SavedData.saveUserPreferences(
        SavedPreferences(pass: _passwordController.text, mail: _emailController.text, uid: user.uid, remb: _rememberMe)
      );

      // request permissions
      _data.fetchAll = true;
      _data.goDefaultHomePage();
    }
    if (mounted) setState(() => loading = false);
  }

  Widget textOptions()
  {
    return Container(
      height: 93,
      alignment: Alignment.center,
      child: Text.rich(
        TextSpan(
          children: [
            TextSpan(
              text: 'Login as a Guest',
              style: Theme.of(context).textTheme.bodySmall!.copyWith(
                    decoration: TextDecoration.underline,
                  ),
              recognizer: TapGestureRecognizer()
                ..onTap = () async {
                  
                  int selectedGrade = 9;

                  await showDialog(
                    context: context,
                    builder: (BuildContext context) => OptionDialog(
                      title: "Select your grade", 
                      initialState: 0,
                      options: const ['9th Grade', '10th Grade', '11th Grade', '12th Grade'],
                      onSelectedOption: (selectedOption) {
                        selectedGrade = selectedOption + 9;
                        guestRegister(selectedGrade);
                      }
                    )
                  );
                  
                },
            ),
            TextSpan(text: ' • ', style: Theme.of(context).textTheme.bodySmall!),

            TextSpan(
              text: 'Register',

              recognizer: TapGestureRecognizer()
                ..onTap = () => setState(() => _data.currentPage = Pages.registerPage),
              
              style: Theme.of(context).textTheme.bodySmall!.copyWith(decoration: TextDecoration.underline),
            ),
          ],
        )
      ),
    );
  }

  @override
  void initState() {
    _data.noError();
    _load();
    super.initState();
  }
  
  @override
  Widget build(BuildContext context) {
    _data = Provider.of<GlobalData>(context);
    
    return loading
     ? loadingScreen(context)
     : Scaffold(
      resizeToAvoidBottomInset: false,
      bottomNavigationBar: textOptions(),
      
      body: SingleChildScrollView(child: 
        Center(child: Container(constraints: const BoxConstraints(maxWidth: 600), child: Padding(
          padding: const EdgeInsets.all(16.0),
          child: Form(key: _formKey, child: 
            AutofillGroup(child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              children: 
              [
                const SizedBox(height: 100.0),
                Container(
                  decoration: BoxDecoration(
                    color: Theme.of(context).colorScheme.primary,
                    borderRadius: const BorderRadius.all(Radius.circular(15))
                    
                    ),
                    padding: const EdgeInsets.all(15),
                  child: const Text("YTApp", style: TextStyle(fontSize: 50, color: Colors.black, fontWeight: FontWeight.bold )),
                ),
                
                const SizedBox(height: 30.0),
                
                Text("Sign in", style: Theme.of(context).textTheme.displayLarge),
                const SizedBox(height: 8.0),

                if (_data.errorMessage.isNotEmpty) showError(_data.errorMessage),

                const SizedBox(height: 12.0),
                Textbox(title: "Email Address", type: TextboxType.email, controller: _emailController),
                const SizedBox(height: 16.0),
                Textbox(showEye: true, title: "Password", type: TextboxType.password, controller: _passwordController),
                const SizedBox(height: 8.0),
                Row(mainAxisAlignment: MainAxisAlignment.start,
                  children: [
                  Checkbox(value: _rememberMe, onChanged: _onClick),
                  const Text("Remember me", style: TextStyle(fontSize: 16),),
                ],),
                
                const SizedBox(height: 16.0),
                
                FilledButton(child: const Padding(padding: EdgeInsets.all(15), child: Text("Login", style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold, color: Colors.black))), onPressed: ()
                  { 
                    if (_formKey.currentState!.validate()) {
                      userSignIn(); 
                    } 
                  }
                ),

                const SizedBox(height: 20),
              ],
            ),
            ),
          ),
        ),
        )
        )
      )
    );
  }
}

*/