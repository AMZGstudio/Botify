import 'dart:typed_data';

import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/theme.dart';
import 'package:client/utils/fetches.dart';
import 'package:client/widgets/service_details.dart';
import 'package:client/widgets/settings_card_expanded.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:client/server_communication/serialization.dart';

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

    // getter to get all the actions, queries and triggers
    Future<Packet> getServiceData(String serviceCode) async {
      Packet packet;
      packet = createGetServiceDataPacket(serviceCode);

      List<int> byteList = Serialization.serializeMessage(packet);

      _data.socket.send(byteList);

      Packet serviceData = await _data.socket.recvPacket();

      return serviceData;
    }

    return Scaffold(
      appBar: AppBar(
        title: const Text("Services"),
        actions: [
          IconButton(
              tooltip: "Add service",
              icon: Icon(Icons.add_outlined, size: getIconSize()),
              onPressed: () => addService()),
          IconButton(
              tooltip: "Refresh",
              icon: Icon(Icons.refresh, size: getIconSize()),
              onPressed: () => Fetch.services(_data)),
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
              ? const Center(
                  child: Text("You don't have any connected services!"),
                )
              : ListView.builder(
                  padding: const EdgeInsets.only(left: 8, right: 8, top: 8),
                  itemCount: _data.services!.length,
                  itemBuilder: (context, index) {
                    MyService service = _data.services![index];
                    return Padding(
                      padding: const EdgeInsets.only(bottom: 8),
                      child: ExpandedCard(
                        title: service.name,
                        description:
                            "ID: ${service.id}, Connection Code: ${service.connectionCode}, IP: ${service.ip}, Port: ${service.port}",
                        onPressed: () {
                          showModalBottomSheet(
                            context: context,
                            isScrollControlled: true,
                            showDragHandle: true,
                            builder: (BuildContext context) {
                              return ServiceDetails(
                                service: service,
                                data: _data,
                                serviceData:
                                    getServiceData(service.connectionCode),
                              );
                            },
                          );
                          // Handle tile tap if needed
                        },
                      ),
                    );
                  },
                )
          : Container(),
    );
  }
}
