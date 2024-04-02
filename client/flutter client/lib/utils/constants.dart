import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:flutter/material.dart';

const mobileWidth = 680;


Future<String?> showNameInputDialog(BuildContext context, String? currentName) async {
    TextEditingController nameController = TextEditingController(text: currentName);

    return await showDialog<String>(
      context: context,
      builder: (BuildContext context) {
        return AlertDialog(
          
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
          title: const Text('Enter Name of Script'),
          content: SizedBox(width: 300, child: TextField(
            controller: nameController,
            decoration: const InputDecoration(hintText: 'Script name', isDense: true),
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

void toggleScriptServerSide(bool isActive, SharedData data, int scriptId) {
  List<int> bytes = [];
  
  if (isActive) {
    bytes = Serialization.serializeMessage(createActivateScriptPacket(scriptId));
  } else {
    bytes = Serialization.serializeMessage(createDisableScriptPacket(scriptId));
  }

  data.socket.send(bytes);
}