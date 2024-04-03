import 'package:client/home_pages/pages/script_ide.dart';
import 'package:client/objects/script.dart';
import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:client/server_communication/socket_connector.dart';
import 'package:client/theme.dart';
import 'package:client/utils/constants.dart';
import 'package:client/utils/fetches.dart';
import 'package:client/widgets/script_on_off_switch.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_code_editor/flutter_code_editor.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:provider/provider.dart';

class EditScriptPage extends StatefulWidget {
  final Script script;
  final List<MyService>? services;

  const EditScriptPage(
      {super.key, required this.script, required this.services});

  @override
  State<EditScriptPage> createState() => _EditScriptPageState();
}

class _EditScriptPageState extends State<EditScriptPage> {
  final CodeController _controller = CodeController();
  String? output;
  SharedData _data = SharedData();
  bool saved = true;

  Future<void> getScriptOutput() async {
    _controller.addListener(() {
      if (_controller.text != widget.script.code) {
        /*if (mounted)*/ setState(() {
          saved = false;
        });
      } else {
        /*if(mounted)*/ setState(() {
          saved = true;
        });
      }
    });

    /*if (mounted)*/ setState(() => output = null);

    _data.socket.send(Serialization.serializeMessage(
        createGetScriptOutputPacket(widget.script.id)));
    var packet = await _data.socket.recvPacket();

    /*if (mounted)*/ setState(
        () => output = packet.data["output"] ?? "No output");
  }

  final Set<LogicalKeyboardKey> _pressedKeys = {};

  @override
  void dispose() {
    HardwareKeyboard.instance.removeHandler(_onKey);
    super.dispose();
  }

  bool _onKey(KeyEvent event) {
    if (event is KeyDownEvent) {
      _pressedKeys.add(event.logicalKey);
    } else if (event is KeyUpEvent) {
      _pressedKeys.remove(event.logicalKey);
    }
    return false;
  }

  bool isKeyPressed(LogicalKeyboardKey key) {
    return _pressedKeys.contains(key);
  }

  @override
  void initState() {
    super.initState();
    HardwareKeyboard.instance.addHandler(_onKey);

    WidgetsBinding.instance.addPostFrameCallback((_) {
      getScriptOutput();
    });
  }

  String getOutputText() {
    if (output == null) {
      return "";
    }
    return "> $output";
  }

  Color getElementColors() {
    return Theme.of(context).brightness == Brightness.dark
        ? Colors.white
        : Colors.black;
  }

  List<String> getNames() {
    List<String> allItems = [];

    if (widget.services != null) {
      for (var service in widget.services!) {
        for (var action in service.actions) {
          allItems.add(action.name);
        }

        for (var query in service.queries) {
          allItems.add(query.name);
        }

        for (var trigger in service.triggers) {
          allItems.add(trigger.name);
        }
      }
    }

    return allItems;
  }
  @override
  Widget build(BuildContext context) {
    _data = Provider.of<SharedData>(context);
    Color color = Theme.of(context).brightness == Brightness.dark
        ? Colors.black
        : Colors.white;

    return Theme(
        data: ThemeData(
          cardColor: Theme.of(context).cardColor,
          useMaterial3: false,
          brightness: Theme.of(context).brightness,
          scaffoldBackgroundColor: color,
          appBarTheme: AppBarTheme(backgroundColor: color, elevation: 0),
        ),
        child: Scaffold(
            appBar: AppBar(
              title: Row(children: [
                Text("${(saved ? '' : '* ')}${widget.script.name}:",
                    style: TextStyle(color: getElementColors())),
                IconButton(
                  icon: Icon(
                    Icons.edit_outlined,
                    size: getIconSize(),
                  ),
                  splashRadius: 20,
                  onPressed: () async {
                    var value =
                        await showNameInputDialog(context, widget.script.name);
                    if (value != null) {
                      setState(() => widget.script.name = value);
                      
                      //TODO: implement server side as well
                      _data.socket.send(Serialization.serializeMessage(
                          createRenameScriptPacket(widget.script.id, widget.script.name)));

                      var response = await _data.socket.recvPacket();
                      Fetch.scripts(_data);
                    }
                  },
                )
                //IconButton(icon: Icon(Icons.edit_outlined, size: getIconSize(),), splashRadius: 20, onPressed: () {},)
              ]),
              leading: IconButton(
                splashRadius: 20,
                onPressed: () {
                  Navigator.of(context).pop();
                },
                icon: Icon(
                  Icons.arrow_back_ios,
                  size: getIconSize(),
                  color: getElementColors(),
                ),
              ),
              actions: [
                ScriptActivationSwitch(onTap: (value) => setState(() {
                  widget.script.isRunning = value;
                  toggleScriptServerSide(value, _data, widget.script.id);
                  Fetch.scripts(_data);
                }), initialValue: widget.script.isRunning),
                const SizedBox(width: 10,),
                IconButton(
                  onPressed: () {
                    save();
                  },
                  color: getElementColors(),
                  icon: Icon(
                    Icons.save_rounded,
                    size: getIconSize(),
                  ),
                  splashRadius: 20,
                ),
                IconButton(
                  onPressed: () {
                    delete();
                  },
                  color: getElementColors(),
                  icon: Icon(
                    Icons.delete_rounded,
                    size: getIconSize(),
                  ),
                  splashRadius: 20,
                )
              ],
            ),
            body: KeyboardListener(
              autofocus: true,
              focusNode: FocusNode(),
              onKeyEvent: (KeyEvent event) {
                // Ctrl+S is pressed
                if (isKeyPressed(LogicalKeyboardKey.controlLeft) &&
                    event.logicalKey == LogicalKeyboardKey.keyS) {
                  save();
                }
              },
              child: Column(children: [
                ScriptIDE(
                  offset: MediaQuery.of(context).size.width < mobileWidth ? const Offset(0, 0) : const Offset(-220.0, 0),
                  extraCustomWords: [
                    ...widget.services
                            ?.map((service) => service.connectionCode) ?? [],
                    
                    ...getNames()
                  ],
                  controller: _controller,
                  initialCode: widget.script.code,
                ),
                Container(
                    clipBehavior: Clip.antiAlias,
                    constraints: const BoxConstraints.expand(height: 100),
                    decoration: BoxDecoration(
                        borderRadius: BorderRadius.circular(10),
                        color: Theme.of(context).cardColor),
                    margin:
                        const EdgeInsets.only(left: 16, right: 16, bottom: 16),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisAlignment: MainAxisAlignment.start,
                      children: [
                        Padding(
                            padding: const EdgeInsets.only(left: 10),
                            child: Row(
                                //mainAxisAlignment: MainAxisAlignment.spaceBetween,
                                children: [
                                  Text("Output:",
                                      style: Theme.of(context)
                                          .textTheme
                                          .bodyMedium!
                                          .copyWith(
                                              fontWeight: FontWeight.bold)),
                                  const Spacer(),
                                  Material(
                                      color: Theme.of(context).cardColor,
                                      child: IconButton(
                                        onPressed: () async {
                                          await Clipboard.setData(ClipboardData(
                                              text: output ?? ""));
                                        },
                                        icon: Icon(Icons.copy_rounded,
                                            size: getIconSize()),
                                        splashRadius: 20,
                                      )),
                                  Material(
                                      color: Theme.of(context).cardColor,
                                      child: IconButton(
                                          onPressed: () async {
                                            await getScriptOutput();
                                          },
                                          icon: Icon(Icons.refresh,
                                              size: getIconSize()),
                                          splashRadius: 20)),
                                ])),
                        Padding(
                            padding: const EdgeInsets.symmetric(horizontal: 10),
                            child: SelectableText(getOutputText(),
                                style: GoogleFonts.robotoMono())),
                        const Spacer(),
                        if (output == null)
                          LinearProgressIndicator(
                              minHeight: 3,
                              color: Theme.of(context).colorScheme.primary,
                              borderRadius: BorderRadius.circular(4),
                              backgroundColor: Colors.transparent)
                      ],
                    )),
                //SizedBox(height: 10,)
              ]),
            )));
  }

  // Function to be called when Ctrl+S is pressed
  void save() async {
    var bytes = Serialization.serializeMessage(
        createEditScriptPacket(widget.script.id, _controller.fullText));
    _data.socket.send(bytes);
    await _data.socket.recvPacket();

    widget.script.code = _controller.fullText;
    setState(() {
      saved = true;
    });

    _data.forceNotifyListeners();
    debugPrint("Saving");

    await Future.delayed(const Duration(milliseconds: 300));
    await getScriptOutput();
  }

  void delete() async {
    var bytes = Serialization.serializeMessage(
        createDeleteScriptPacket(widget.script.id));
    _data.socket.send(bytes);
    await _data.socket.recvPacket();

    if (_data.scripts != null) {
      _data.scripts!.remove(widget.script);
    }
    _data.forceNotifyListeners();
    if (mounted) Navigator.of(context).pop();
    debugPrint("Deleting");
  }
}
