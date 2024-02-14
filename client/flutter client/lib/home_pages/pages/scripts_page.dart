import 'package:client/home_pages/pages/edit_script_page.dart';
import 'package:client/home_pages/pages/upload_script_page.dart';
import 'package:client/objects/script.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:client/theme.dart';
import 'package:client/utils/page_launcher.dart';
import 'package:client/widgets/script_preview.dart';
import 'package:fading_widget_animation/core/fading_widget.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:responsive_grid/responsive_grid.dart';

class ScriptsPage extends StatefulWidget {
  final bool showFadeIn;
  const ScriptsPage({super.key, required this.showFadeIn});

  @override
  State<ScriptsPage> createState() => _ScriptsPageState();
}

class _ScriptsPageState extends State<ScriptsPage> {
  final GlobalKey<NavigatorState> scriptsNavigatorKey = GlobalKey<NavigatorState>();
  bool isScriptsEmptyOnStart = false;

  SharedData _data = SharedData();
  
  @override
  void initState() {
    // TODO: implement initState
    super.initState();
    
  }

  Duration getDuration() {
    return widget.showFadeIn
    ? Duration(milliseconds: 300)
    : Duration();
  }

  void addScript() {
    if (_data.scripts == null) {
      showError();
    }

    var script = Script(id: -1, code: "", name: "", description: "", isRunning: true);
    pageLauncher(context, UploadScriptPage(script: script, services: _data.services));
  }

  void navigateToPopupPage(Widget page) {
    scriptsNavigatorKey.currentState!.push(
      PageRouteBuilder(
        pageBuilder: (context, animation, secondaryAnimation) {
          // Your alert detail page content here
          return page;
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
              bottomNavigationBar: _data.scripts == null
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
                  IconButton(
                    tooltip: "Refresh",
                    icon: Icon(Icons.refresh, size: getIconSize()),
                    onPressed: () {
                      // Handle the plus icon action here
                      // You can navigate to a new screen or perform any other action
                      // For example, you can show a dialog, navigate to a new screen, etc.
                      _data.scripts = null;
                      _data.loadScripts();
                    },
                  ),
                ],
              ),
              body: FadingWidgetAnimator(
                curve: Curves.bounceInOut,
              duration: getDuration(),
              child: 
            _data.scripts != null 
              ? (_data.scripts!.isEmpty)
              
                ? const Center(child: Text("You don't have any scripts!"),)
                : Padding(
                        padding: const EdgeInsets.all(10),
                        child: ResponsiveGridList(
                          desiredItemWidth: 240,
                          //squareCells: true,
                          minSpacing: 3,
                          children: List.generate(_data.scripts!.length, (index) => index).map((index)
                          {
                            return Padding(padding: const EdgeInsets.all(4), child: InkWell(
                              borderRadius: BorderRadius.circular(15.0),
          
                              onTap: () {
                                navigateToPopupPage(EditScriptPage(script: _data.scripts![index], services: _data.services));
                                //pageLauncher(context, EditScriptPage(script: scripts![index]));
                              },
                              child: ScriptPreview(script: _data.scripts![index])));
                          }).toList(),
                          
                        )
                      )
                    
              : Container(),
              )
            );
            }
          );
        });
  }
}
