
import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/theme.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

class GuidePage extends StatefulWidget {
  const GuidePage({super.key});

  @override
  State<GuidePage> createState() => _GuidePageState();
}

class _GuidePageState extends State<GuidePage> {
  
  SharedData _data = SharedData();

  void addService() {}
  
@override
Widget build(BuildContext context) {
  _data = Provider.of<SharedData>(context);

  return Scaffold(
    appBar: AppBar(
      title: const Text("Guide"),
    ),

    body: Container(),
  );
}
}