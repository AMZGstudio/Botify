import 'dart:developer';

import 'package:client/objects/script.dart';
import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';

enum FetchStatus {none, doFetch, completed }

class Fetch {

  static FetchStatus scriptsStatus = FetchStatus.none;
  static FetchStatus servicesStatus = FetchStatus.none;

  static void scripts(SharedData data) async {
    data.scripts = null;
    data.socket.send(Serialization.serializeMessage(createGetAllScriptsPacket()));
    var packet = await data.socket.recvPacket();

    List<Script> scripts = [];

    if (packet.data['scripts'] != null) {
      for (var packet in packet.data['scripts']) {
        scripts.add(Script(
          code: packet['code'],
          name: packet['name'],
          id: packet['id'],
          isRunning: true, // TODO
          description: packet['description']));
      }
    }

    scriptsStatus = FetchStatus.completed;
    data.scripts = scripts;
  }

  static void services(SharedData data) async {
    data.services = null;
    data.socket.send(Serialization.serializeMessage(createGetAllServicesPacket()));
    var packet = await data.socket.recvPacket();
    
    List<MyService> services = [];
    
    if (packet.data['services'] != null) {
      for (var packet in packet.data['services']) {
        services.add(MyService(
          id: packet['id'],
          ip: packet['ip'],
          port: packet['port'],
          name: packet['name'],
          userId: packet['uid'],
          connectionCode: packet['connectionCode'],
        ));
      }
    
    }

    servicesStatus = FetchStatus.completed;
    data.services = services;
  }

  static void fetchAll(SharedData data) {
    scripts(data);
    services(data);
  }

  static void reset() {
    scriptsStatus = FetchStatus.none;
    servicesStatus = FetchStatus.none;
  }

}