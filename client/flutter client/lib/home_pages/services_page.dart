
import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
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

  void addService() {}
  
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
        IconButton(
                    tooltip: "Refresh",
                    icon: Icon(Icons.refresh, size: getIconSize()),
                    onPressed: () {
                      // Handle the plus icon action here
                      // You can navigate to a new screen or perform any other action
                      // For example, you can show a dialog, navigate to a new screen, etc.
                      _data.services = null;
                      _data.loadServices();
                    },
                  ),
      ],
    ),
    bottomNavigationBar: _data.services == null
     ? LinearProgressIndicator(
        minHeight: 3,
        borderRadius: BorderRadius.circular(4),
        backgroundColor: Colors.transparent)
     : null,

    body: _data.services != null
     ? (_data.services!.isEmpty)
      ? const Center(child: Text("You don't have any connected services!"),)
      : ListView.builder(
        itemCount: _data.services!.length,
        itemBuilder: (context, index) {
          MyService service = _data.services![index];
          return ListTile(
            title: Text(service.name),
            subtitle: Text("ID: ${service.id}, Connection Code: ${service.connectionCode}, IP: ${service.ip}, Port: ${service.port}"),
            onTap: () {
              // Handle tile tap if needed
            },
          );
        },
      )
     : Container(),
  );
}
}