import 'package:client/objects/script.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:client/theme.dart';
import 'package:client/widgets/script_preview.dart';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:provider/provider.dart';

class ScriptsPage extends StatefulWidget {
  const ScriptsPage({super.key});

  @override
  State<ScriptsPage> createState() => _ScriptsPageState();
}

class _ScriptsPageState extends State<ScriptsPage> {
  SharedData _data = SharedData();
  List<Script> scripts = [];

  void addScript() {}

  void loadScripts() async {
    var bytes = Serialization.serializeMessage(createGetAllScriptsPacket());
    _data.socket.send(bytes);

    var packet = await _data.socket.recvPacket();
    print(packet.code);

    setState(() {
      if (packet.data['scripts'] != null) {
        for (var packet in packet.data['scripts']) {
          scripts.add(Script(
              code: packet['code'],
              name: packet['name'],
              id: packet['id'],
              description: packet['description']));
          print(packet);
        }
      }
    });
  }

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => loadScripts());
  }

  @override
  Widget build(BuildContext context) {
    _data = Provider.of<SharedData>(context);

    return Scaffold(
      appBar: AppBar(
        //backgroundColor: Theme.of(context).colorScheme.inversePrimary,
        title: const Text("Scripts"),
        actions: [
          IconButton(
            tooltip: "Add script",
            icon: Icon(Icons.add_outlined, size: getIconSize()),
            onPressed: () {
              // Handle the plus icon action here
              // You can navigate to a new screen or perform any other action
              // For example, you can show a dialog, navigate to a new screen, etc.
              addScript();
            },
          ),
        ],
      ),
      body: 
      (scripts.isEmpty)
       ? const Center(child: Text("You don't have any connected services!"),)
       : SizedBox(
          height: 200, // Set a fixed height for the cards
          child: Padding(
              padding: const EdgeInsets.all(10),
              child: ListView.builder(
                scrollDirection: Axis.horizontal,
                itemCount: scripts.length,
                itemBuilder: (context, index) {
                  return ScriptPreview(script: scripts[index]);
                },
              ))),
      
    );
  }
}
