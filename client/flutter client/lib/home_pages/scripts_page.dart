import 'package:client/home_pages/edit_script_page.dart';
import 'package:client/objects/script.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:client/theme.dart';
import 'package:client/utils/page_launcher.dart';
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
  final GlobalKey<NavigatorState> scriptsNavigatorKey = GlobalKey<NavigatorState>();

  SharedData _data = SharedData();
  List<Script>? scripts;

  void addScript() {
  }

  void loadScripts() async {
    var bytes = Serialization.serializeMessage(createGetAllScriptsPacket());
    _data.socket.send(bytes);

    var packet = await _data.socket.recvPacket();
    print(packet.code);

    setState(() {
      scripts = [];
      
      if (packet.data['scripts'] != null) {
        for (var packet in packet.data['scripts']) {
          scripts!.add(Script(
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

  void navigateToEditScriptPage(Script script) {
    scriptsNavigatorKey.currentState!.push(
      PageRouteBuilder(
        pageBuilder: (context, animation, secondaryAnimation) {
          // Your alert detail page content here
          return EditScriptPage(script: script);
        },
        transitionsBuilder: (context, animation, secondaryAnimation, child) {
          const begin = Offset(0.0, 1.0);
          const end = Offset.zero;
          const curve = Curves.easeInOut;
          var tween = Tween(begin: begin, end: end).chain(CurveTween(curve: curve));
          var offsetAnimation = animation.drive(tween);

          return SlideTransition(
            position: offsetAnimation,
            child: child,
          );
        },
      )
    );
  }

  @override
  Widget build(BuildContext context) {
    _data = Provider.of<SharedData>(context);

    return Navigator(
        key: scriptsNavigatorKey,
        onGenerateRoute: (settings) {
          return MaterialPageRoute(
            builder: (context) {
              // Your alert list content here
            return Scaffold(
              bottomNavigationBar: scripts == null
               ? LinearProgressIndicator(
                    minHeight: 3,
                    borderRadius: BorderRadius.circular(4),
                    backgroundColor: Colors.transparent)
               : null,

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
              body: scripts != null 
              ? (scripts!.isEmpty)
                ? const Center(child: Text("You don't have any scripts!"),)
                : SizedBox(
                    height: 200, // Set a fixed height for the cards
                    child: Padding(
                        padding: const EdgeInsets.all(10),
                        child: ListView.builder(
                          scrollDirection: Axis.horizontal,
                          itemCount: scripts!.length,
                          itemBuilder: (context, index) {
                            return Padding(padding: EdgeInsets.all(0), child: InkWell(
                              borderRadius: BorderRadius.circular(15.0),
          
                              onTap: () {
                                //navigateToEditScriptPage(scripts![index]);
                                pageLauncher(context, EditScriptPage(script: scripts![index]));
                              },
                              child: ScriptPreview(script: scripts![index])));
                          },
                        )
                      )
                    )
              : Container(),
              );
            }
          );
        });
  }
}
