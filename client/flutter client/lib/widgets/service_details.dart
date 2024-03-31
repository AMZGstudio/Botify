import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:client/utils/fetches.dart';
import 'package:clipboard/clipboard.dart';
import 'package:flutter/material.dart';

class ServiceDetails extends StatefulWidget {
  final MyService service;
  final SharedData data;
  final Future<Packet> futureServiceData;
  const ServiceDetails(
      {super.key,
      required this.service,
      required this.data,
      required this.futureServiceData});

  @override
  State<ServiceDetails> createState() => _ServiceDetailsState();
}

class _ServiceDetailsState extends State<ServiceDetails> {
  // set packet as empty packet with code 0 and data as empty Map<String, dynamic>
  late Packet serviceData;
  bool isLoaded = false;

  @override
  void initState() {
    super.initState();
    widget.futureServiceData.then((value) {
      setState(() {
        serviceData = value;
        isLoaded = true;
      });
    });
  }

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
                'Service Details - ${widget.service.name}',
                style: const TextStyle(
                  fontWeight: FontWeight.bold,
                  fontSize: 18.0,
                ),
              ),
              IconButton(
                  onPressed: () async {
                    Navigator.of(context).pop();
                    widget.data.socket.send(Serialization.serializeMessage(
                        createDeleteServicePacket(
                            widget.service.connectionCode)));
                    await widget.data.socket.recvPacket();
                    Fetch.services(widget.data);
                  },
                  icon: const Icon(Icons.delete_outline))
            ],
          ),
          const SizedBox(height: 10.0),
          buildInfoRow(
              'Connection Code', widget.service.connectionCode, context),
          buildInfoRow('IP', widget.service.ip, context),
          buildInfoRow('Port', widget.service.port.toString(), context),
          buildInfoRow('ID', widget.service.id.toString(), context),
          const SizedBox(height: 10.0),
          if (isLoaded) ServiceDataWidget(serviceData: serviceData.data),
          const SizedBox(height: 16.0),
        ],
      ),
    );
  }
}

class ServiceDataWidget extends StatelessWidget {
  final Map<String, dynamic> serviceData;

  const ServiceDataWidget({super.key, required this.serviceData});

  @override
  Widget build(BuildContext context) {
    var values = serviceData['values'];
    var actions = values['actions'];
    var queries = values['queries'];
    var triggers = values['triggers'];

    return Expanded(
      child: ListView(
        children: <Widget>[
          const Text('Actions:', style: TextStyle(fontWeight: FontWeight.bold)),
          ...actions
              .map((action) => RichText(
                    text: TextSpan(
                      children: <TextSpan>[
                        TextSpan(
                            text: '   ${action['Name']}\n',
                            style: DefaultTextStyle.of(context)
                                .style
                                .copyWith(fontWeight: FontWeight.bold)),
                        TextSpan(
                            text: '    - ',
                            style: DefaultTextStyle.of(context)
                                .style
                                .copyWith(fontWeight: FontWeight.bold)),
                        TextSpan(
                            text: 'Params: ${action['Params'] ?? 'none'}',
                            style:
                                const TextStyle(fontWeight: FontWeight.normal)),
                      ],
                    ),
                  ))
              .toList(),
          const Text('Queries:', style: TextStyle(fontWeight: FontWeight.bold)),
          ...queries
              .map((query) => RichText(
                    text: TextSpan(
                      children: <TextSpan>[
                        TextSpan(
                            text: '   ${query['Name']}\n',
                            style: DefaultTextStyle.of(context)
                                .style
                                .copyWith(fontWeight: FontWeight.bold)),
                        TextSpan(
                            text: '    - ',
                            style: DefaultTextStyle.of(context)
                                .style
                                .copyWith(fontWeight: FontWeight.bold)),
                        TextSpan(
                            text:
                                'ReturnType: ${query['ReturnType'] ?? 'none'}\n',
                            style:
                                const TextStyle(fontWeight: FontWeight.normal)),
                        TextSpan(
                            text: '    - ',
                            style: DefaultTextStyle.of(context)
                                .style
                                .copyWith(fontWeight: FontWeight.bold)),
                        TextSpan(
                            text: 'Params: ${query['Params'] ?? 'none'}',
                            style:
                                const TextStyle(fontWeight: FontWeight.normal)),
                      ],
                    ),
                  ))
              .toList(),
          const Text('Triggers:',
              style: TextStyle(fontWeight: FontWeight.bold)),
          ...triggers
              .map((trigger) => RichText(
                    text: TextSpan(
                      children: <TextSpan>[
                        TextSpan(
                            text: '   ${trigger['Name']}\n',
                            style: DefaultTextStyle.of(context)
                                .style
                                .copyWith(fontWeight: FontWeight.bold)),
                        TextSpan(
                            text: '    - ',
                            style: DefaultTextStyle.of(context)
                                .style
                                .copyWith(fontWeight: FontWeight.bold)),
                        TextSpan(
                            text:
                                'ValueTypes: ${trigger['ValueTypes'] ?? 'none'}',
                            style:
                                const TextStyle(fontWeight: FontWeight.normal)),
                      ],
                    ),
                  ))
              .toList(),
        ],
      ),
    );
  }
}
