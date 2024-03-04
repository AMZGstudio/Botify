
import 'package:client/home_pages/pages/script_ide.dart';
import 'package:client/objects/script.dart';
import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:client/theme.dart';
import 'package:client/utils/fetches.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_code_editor/flutter_code_editor.dart';
import 'package:provider/provider.dart';

class UploadScriptPage extends StatefulWidget {
  final Script script;
  final List<MyService>? services;

  const UploadScriptPage({super.key, required this.script, required this.services});

  @override
  State<UploadScriptPage> createState() => _UploadScriptPageState();
}

class _UploadScriptPageState extends State<UploadScriptPage> {
  final CodeController _controller = CodeController();
  SharedData     _data = SharedData();
    
  Future<String?> showNameInputDialog(BuildContext context) async {
    TextEditingController nameController = TextEditingController();

    return await showDialog<String>(
      context: context,
      builder: (BuildContext context) {
        return AlertDialog(
          
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
          title: Text('Enter Name of Script'),
          content: Container(width: 300, child: TextField(
            controller: nameController,
            decoration: InputDecoration(hintText: 'Script name', isDense: true),
          )),
          actions: <Widget>[
            TextButton(
              onPressed: () {
                Navigator.of(context).pop(nameController.text);
              },
              child: Text('OK', style: Theme.of(context).textTheme.bodyMedium,),
            ),
          ],
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    _data = Provider.of<SharedData>(context);
    Color color = Theme.of(context).brightness == Brightness.dark ? Colors.black : Colors.white;

    return Theme(
      data: ThemeData(
        cardColor: Theme.of(context).cardColor,
        useMaterial3: false,
        brightness: Theme.of(context).brightness,
        scaffoldBackgroundColor: color,
        appBarTheme: AppBarTheme(backgroundColor: color, elevation: 0),
      ),

      child: Scaffold(
        bottomNavigationBar: Container(
        //color: Colors.white,
        child: Padding(
          padding: const EdgeInsets.all(8.0),
          child: Row(
            children: [
              IconButton(tooltip: "Save script", splashRadius: 20, onPressed: () { save(); }, icon: Icon(Icons.check), color: Colors.green,),
              IconButton(tooltip: "Discard script", splashRadius: 20, onPressed: () { Navigator.of(context).pop(); }, icon: Icon(Icons.close), color: Colors.redAccent)
            ],
          ),
        )
        ),
        //persistentFooterAlignment: AlignmentDirectional.bottomStart,
        
        appBar: AppBar(
          title: Row(children: [
            Text(widget.script.name.isEmpty ? "[script name]" : widget.script.name), 
            IconButton(icon: Icon(Icons.edit_outlined, size: getIconSize(),), splashRadius: 20, onPressed: () async { 
              var value = await showNameInputDialog(context);
              if (value != null) {
                setState(() => widget.script.name =  value);
              }
            },)
          ]),

          leading: IconButton(
            splashRadius: 20, onPressed: () {Navigator.of(context).pop();},
            icon: Icon(Icons.arrow_back_ios, size: getIconSize()),
          ),
        ),
        body: RawKeyboardListener(
          autofocus: true,
          focusNode: FocusNode(),
          onKey: (RawKeyEvent event) { // Ctrl+S is pressed
            if (event.isControlPressed && event.logicalKey == LogicalKeyboardKey.keyS) {save();}
          },
          child: Column(children: [ScriptIDE(
            extraCustomWords: [...widget.services?.map((service) => service.connectionCode) ?? [],],
            controller: _controller,
            initialCode: widget.script.code,
            offset: Offset(0,0),
            ),
            Divider(height: 1, color: Theme.of(context).colorScheme.outline.withOpacity(0.6),),
          ]),
        )
      )
    );
  }

  // Function to be called when Ctrl+S is pressed
  void save() async {

    if (widget.script.name.isEmpty)
    {
      
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
          action: SnackBarAction(label: "OK", onPressed: () => ScaffoldMessenger.of(context).hideCurrentSnackBar()),
          width: 450,
          behavior: SnackBarBehavior.floating,
          content: Row(children: [Icon(Icons.error, color: Theme.of(context).colorScheme.onError,), SizedBox(width: 10), Text("Please set the script name before saving.")]),
        ),
      );
      return;
    }
    var msg = Serialization.serializeMessage(createUploadScriptPacket(widget.script.name, _controller.fullText));
    _data.socket.send(msg);
    Navigator.of(context).pop();

    await _data.socket.recvPacket();
    Fetch.scripts(_data);

    _data.forceNotifyListeners();
    print("uploading script");

  }
}