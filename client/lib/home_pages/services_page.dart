import 'dart:developer';

import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:client/theme.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

class ServicesPage extends StatefulWidget {
  const ServicesPage({super.key});

  @override
  State<ServicesPage> createState() => _ServicesPageState();
}

class _ServicesPageState extends State<ServicesPage> {
  
  SharedData _data = SharedData();
  List<MyService> services = [];

  void addService() {}

  void loadScripts() async {
    var bytes = Serialization.serializeMessage(createGetAllServicesPacket());
    _data.socket.send(bytes);

    var packet = await _data.socket.recvPacket();
    print(packet.code);

    print(packet.data);
    setState(() {
      if (packet.data['scripts'] != null) {
        for (var packet in packet.data['services']) {
          services.add(MyService(
            id: packet['id'],
            userId: packet['uid'],
            connectionCode: packet['connectionCode'],
            ip: packet['ip'],
            port: packet['port'],
            name: packet['name']
              ));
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
      title: const Text("Services"),
      actions: [
        IconButton(
          tooltip: "Add service",
          icon: Icon(Icons.add_outlined, size: getIconSize()),
          onPressed: () {
            addService();
          },
        ),
      ],
    ),
    body: (services.isEmpty)
     ? const Center(child: Text("You don't have any connected services!"),)
     : ListView.builder(
      itemCount: services.length,
      itemBuilder: (context, index) {
        MyService service = services[index];
        return ListTile(
          title: Text(service.name),
          subtitle: Text("ID: ${service.id}, Connection Code: ${service.connectionCode}"),
          onTap: () {
            // Handle tile tap if needed
          },
        );
      },
    ),
  );
}
}