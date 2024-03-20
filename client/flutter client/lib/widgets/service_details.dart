import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:clipboard/clipboard.dart';
import 'package:flutter/material.dart';

class ServiceDetails extends StatelessWidget {
  final MyService service;
  final SharedData data;
  final Future<Packet> serviceData;
  const ServiceDetails(
      {super.key,
      required this.service,
      required this.data,
      required this.serviceData});

  // asks for value and context to show a snackbar
  void copyToClipboard(String value, BuildContext context) {
    FlutterClipboard.copy(value).then((value) => ScaffoldMessenger.of(context)
        .showSnackBar(const SnackBar(content: Text('Copied to clipboard'))));
  }

  Widget buildInfoRow(String key, String value, BuildContext context) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.start,
      children: [
        IconButton(
          visualDensity: VisualDensity.compact,
          onPressed: () {
            copyToClipboard(value, context);
          },
          icon: const Icon(Icons.copy_outlined, size: 18),
        ),
        Text.rich(
          TextSpan(
            children: [
              TextSpan(
                  text: '$key: ',
                  style: const TextStyle(fontWeight: FontWeight.bold)),
              TextSpan(text: value),
            ],
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity, // Set width to the maximum available

      padding: const EdgeInsets.symmetric(horizontal: 16.0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Text(
                'Service Details - ${service.name}',
                style: const TextStyle(
                  fontWeight: FontWeight.bold,
                  fontSize: 18.0,
                ),
              ),
              IconButton(
                  onPressed: () async {
                    Navigator.of(context).pop();
                    data.socket.send(Serialization.serializeMessage(
                        createDeleteServicePacket(service.connectionCode)));
                    await data.socket.recvPacket();
                  },
                  icon: const Icon(Icons.delete_outline))
            ],
          ),
          const SizedBox(height: 10.0),
          buildInfoRow('Connection Code', service.connectionCode, context),
          buildInfoRow('IP', service.ip, context),
          buildInfoRow('Port', service.port.toString(), context),
          buildInfoRow('ID', service.id.toString(), context),
          const SizedBox(height: 10.0),
          const Text('- Actions:'),
          const Padding(
            padding: EdgeInsets.only(left: 16.0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('  * Action 1'),
                Text('  * Action 2'),
              ],
            ),
          ),
          const SizedBox(height: 10.0),
          const Text('- Triggers:'),
          Padding(
            padding: const EdgeInsets.only(left: 16.0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text('  * Trigger 1'),
                const Text('  * Trigger 2'),
                FutureBuilder<Packet>(
                  future: serviceData, // replace with your Future
                  builder:
                      (BuildContext context, AsyncSnapshot<Packet> snapshot) {
                    // Check if the Future is still loading
                    if (snapshot.connectionState == ConnectionState.waiting) {
                      return const Text('Temporary text');
                    } else {
                      // Future has completed, show the real data
                      if (snapshot.hasError) {
                        return Text('Error: ${snapshot.error}');
                      } else {
                        return Text(
                            '  * ${snapshot.data?.data.toString() ?? ''}');
                      }
                    }
                  },
                )
              ],
            ),
          ),
          const SizedBox(height: 16.0),
        ],
      ),
    );
  }
}
