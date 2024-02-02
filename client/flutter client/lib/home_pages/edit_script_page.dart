import 'package:client/objects/script.dart';
import 'package:client/theme.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_code_editor/flutter_code_editor.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:highlight/languages/lua.dart';

class EditScriptPage extends StatefulWidget {
  Script script;
  EditScriptPage({super.key, required this.script});

  @override
  State<EditScriptPage> createState() => _EditScriptPageState();
}


class _EditScriptPageState extends State<EditScriptPage> {
  bool saved = true;
  String oldCode = "";
  final controller = CodeController(
    language: myLua,
    params: const EditorParams(tabSpaces: 4)
  );
  
  // Optionally add a back button

  @override
  void initState() {
    controller.autocompleter.blacklist = ['wait_trigger', 'perform_action', 'send_query'];
    controller.autocompleter.setCustomWords(["wait_trigger(serviceCode, triggerName)", "perform_action(serviceCode, actionName, numberParams, params...)", "send_query(serviceCode, query, numberParams, params...)"]);
    controller.text = widget.script.code;
    oldCode = widget.script.code;

    controller.addListener(() { if (controller.text != oldCode) { setState(() {saved = false;}); }});
    super.initState();
  }


  @override
  Widget build(BuildContext context) {
    Color color = Theme.of(context).brightness == Brightness.dark ? Colors.black : Colors.white;

    return Theme(data: ThemeData(useMaterial3: false, brightness: Theme.of(context).brightness, scaffoldBackgroundColor: color, appBarTheme: AppBarTheme(backgroundColor: color, elevation: 0)), child: Scaffold(
      
      appBar: AppBar(
        title: Text(
          (saved ? '' : '* ') + widget.script.name + ":",
          style: const TextStyle(fontWeight: FontWeight.bold), 
        ),
        leading: IconButton(onPressed: () {Navigator.of(context).pop();}, icon: Icon(Icons.arrow_back_ios, size: getIconSize(),)),),
      body: RawKeyboardListener(
        autofocus: true,
        focusNode: FocusNode(),
        onKey: (RawKeyEvent event) {
          if (event.isControlPressed && event.logicalKey == LogicalKeyboardKey.keyS) {
            // Ctrl+S is pressed, call your function here
            handleCtrlS();
          }
        },
        child: Container(
          margin: EdgeInsets.symmetric(horizontal: 16), 
          child: SingleChildScrollView(
                child: CodeTheme(
                  data: CodeThemeData(styles: getScriptTheme()),
                  child: CodeField(
                    
                    textStyle: GoogleFonts.robotoMono().copyWith(fontSize: 14),
                    controller: controller,
                    gutterStyle: GutterStyle(margin: 10, width: 60),
                  ),
                ),
                
          ),
        ),
      ),
    ),
    );
  }

  // Function to be called when Ctrl+S is pressed
    void handleCtrlS() {
      setState(() {
        saved = true;
      });
      // Your code to handle Ctrl+S goes here
      // Call the function you need to execute on Ctrl+S
      print("Ctrl+S pressed. Call your function here.");
    }
}