import 'package:client/objects/script.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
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
      for (var packet in packet.data['scripts']) {
        scripts.add(Script(
            code: packet['code'],
            name: packet['name'],
            id: packet['id'],
            description: packet['description']));
        print(packet);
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
              icon: Icon(Icons.add_outlined),
              onPressed: () {
                // Handle the plus icon action here
                // You can navigate to a new screen or perform any other action
                // For example, you can show a dialog, navigate to a new screen, etc.
                addScript();
              },
            ),
            ],
          ),
          body: SizedBox(
              height: 200, // Set a fixed height for the cards
              child: Padding(
                  padding: const EdgeInsets.all(10),
                  child: ListView.builder(
                    scrollDirection: Axis.horizontal,
                    itemCount: scripts.length,
                    itemBuilder: (context, index) {
                      return SizedBox(
                        width: 200, // Set a fixed width for the cards
                        child: Card(
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(15.0),
                          ),
                          color: Theme.of(context)
                              .cardColor, // You can set your desired card color here
                          child: Padding(
                            padding: const EdgeInsets.all(8.0),
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  scripts[index].name,
                                  style: const TextStyle(
                                    fontSize: 18,
                                    fontWeight: FontWeight.bold,
                                  ),
                                ),
                                if (scripts[index].description.isNotEmpty)
                                  const SizedBox(height: 8),
                                if (scripts[index].description.isNotEmpty)
                                  Text(
                                    scripts[index].description,
                                    style: const TextStyle(
                                      fontSize: 16,
                                    ),
                                  ),
                                const SizedBox(height: 8),
                                Text(
                                  scripts[index].code,
                                  style: GoogleFonts.robotoMono(
                                    fontSize: 14,
                                  ),
                                ),
                              ],
                            ),
                          ),
                        ),
                      );
                    },
                  )
                )
              ),
              floatingActionButton: FloatingActionButton.extended(
                label: const Text("Add Script"),
                onPressed: addScript,
                icon: const Icon(Icons.add),
              ),
            );
  }
}