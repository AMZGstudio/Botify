

import 'package:client/objects/shared_data.dart';
import 'package:flutter/material.dart';

Future<String> showServerAddressSettings(BuildContext context, SharedData data, String? address, bool positioned) async {
  TextEditingController ipController = TextEditingController(text: address);
  final formKey = GlobalKey<FormState>();

  String? validateIP(String? value) {
    return null;
    if (value == null) {
      return "Enter an IP address!";
    }

    // IP address validation using a simple regex
    final ipRegex =
        RegExp(r'^(?:[0-9]{1,3}\.){3}[0-9]{1,3}$');
    if (!ipRegex.hasMatch(value)) {
      return 'Enter a valid IP address';
    }
    return null;
  }

  String? validatePort(String? value) {
    if (value == null) {
      return "Enter a Port!";
    }
    
    // Port validation - check if it's a valid integer within a specified range
    try {
      final port = int.parse(value);
      if (port < 1 || port > 65535) {
        return 'Enter a valid port (1-65535)';
      }
    } catch (e) {
      return 'Enter a valid port';
    }
    return null;
  }
  
  var dialog = AlertDialog(
              
    insetPadding: const EdgeInsets.all(0),
    shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
    title: const Text('Server Settings'),
    content: SizedBox(
      width: 150,
      child: Form(key: formKey, 
        child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text("Server address:"),
          TextFormField(
            controller: ipController,
            decoration: const InputDecoration(
              hintText: 'Address',
              isDense: true,
            ),
            // Add IP address validation
            validator: validateIP,
          ),
          const SizedBox(height: 20,),
          
        ],
      ),
      ),
    ),
    actions: <Widget>[
      TextButton(
        onPressed: () {
          // Check if both IP and port are valid before saving
          if (formKey.currentState!.validate()) {
            Navigator.of(context).pop();
            data.changeSettings("address", ipController.text);
          }
        },
        child: Text('Save', style: Theme.of(context).textTheme.bodyMedium,),
      ),
    ],
  );

  await showDialog<String>(
    context: context,
    barrierColor: positioned ? Colors.transparent : null,
    builder: (BuildContext context) {
      
      return positioned
       ? Stack(
        children: [
          Positioned(
            top: 50, // Adjust the top position as needed
            right: 10, // Adjust the left position as needed
            child: dialog
          )
        ]
      )
      : dialog;
    },
  );

  return ipController.text;
}
