import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:client/theme.dart';
import 'package:clipboard/clipboard.dart';
import 'package:flutter/material.dart';

class ServiceDetails extends StatelessWidget {
  final MyService service;
  final SharedData data;
  const ServiceDetails({super.key, required this.service, required this.data});
  
  void copyToClipboard(String value) {
    FlutterClipboard.copy(value).then(( value ) => ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: content)
    ));
  }

  Widget buildInfoRow(String key, String value) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.start,
      children: [
        IconButton(
          visualDensity:VisualDensity.compact ,
          onPressed: () {
            copyToClipboard(value);
          },
          icon: Icon(Icons.copy_outlined, size: 18),
        ),
        Text.rich(
          TextSpan(
            children: [
              TextSpan(text: '$key: ', style: TextStyle(fontWeight: FontWeight.bold)),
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

      padding: EdgeInsets.symmetric(horizontal: 16.0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Text(
                'Service Details - ' + service.name,
                style: TextStyle(
                  fontWeight: FontWeight.bold,
                  fontSize: 18.0,
                ),
              ),
              IconButton(onPressed: () async {
                Navigator.of(context).pop();
                data.socket.send(Serialization.serializeMessage(createDeleteServicePacket(service.connectionCode)));
                var packet = await data.socket.recvPacket();
              }, icon: Icon(Icons.delete_outline))
            ],
          ),
          SizedBox(height: 10.0),
          buildInfoRow('Connection Code', service.connectionCode),
          buildInfoRow('IP', service.ip),
          buildInfoRow('Port', service.port.toString()),
          buildInfoRow('ID', service.id.toString()),
          SizedBox(height: 10.0),

          Text('- Actions:'),
          Padding(
            padding: const EdgeInsets.only(left: 16.0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('  * Action 1'),
                Text('  * Action 2'),
              ],
            ),
          ),
          SizedBox(height: 10.0),
          Text('- Triggers:'),
          Padding(
            padding: const EdgeInsets.only(left: 16.0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('  * Trigger 1'),
                Text('  * Trigger 2'),
              ],
            ),
          ),
          SizedBox(height: 16.0),
        ],
      ),
    );
  }
}