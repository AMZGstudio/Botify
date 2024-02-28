

import 'package:client/objects/shared_data.dart';
import 'package:flutter/material.dart';

Future<(String, int)> showServerAddressSettings(BuildContext context, SharedData data, String? ip, int? port) async {
  TextEditingController ipController = TextEditingController(text: ip);
  TextEditingController portController = TextEditingController(text: port.toString());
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

  await showDialog<String>(
    context: context,
    barrierColor: Colors.transparent,
    builder: (BuildContext context) {
      
      return Stack(
        children: [
          Positioned(
            top: 50, // Adjust the top position as needed
            right: 10, // Adjust the left position as needed
            child: AlertDialog(
              
              insetPadding: EdgeInsets.all(0),
              shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
              title: Text('Server Settings'),
              content: Container(
                width: 150,
                child: Form(key: formKey, 
                  child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text("IP Address:"),
                    TextFormField(
                      controller: ipController,
                      decoration: InputDecoration(
                        hintText: 'IP',
                        isDense: true,
                      ),
                      // Add IP address validation
                      validator: validateIP,
                    ),
                    SizedBox(height: 20,),
                    Text("Port: (ex. 8080)"),
                    TextFormField(
                      controller: portController,
                      decoration: InputDecoration(
                        hintText: 'Port',
                        isDense: true,
                      ),
                      // Add port validation
                      validator: validatePort,
                    ),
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
                      data.changeSettings("ip", ipController.text);
                      data.changeSettings("port", int.parse(portController.text));
                    }
                  },
                  child: Text('Save', style: Theme.of(context).textTheme.bodyMedium,),
                ),
              ],
            )
          )
        ]
      );
    },
  );

  return (ipController.text, int.parse(portController.text));
}
