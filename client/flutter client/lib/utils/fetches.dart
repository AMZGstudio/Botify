
import 'dart:collection';

import 'package:client/objects/script.dart';
import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/deserialization.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:highlight/languages/q.dart';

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
          isRunning: packet['enabled'],
          description: packet['description']));
      }
    }

    scriptsStatus = FetchStatus.completed;
    data.scripts = scripts;
  }

  // getter to get all the actions, queries and triggers
  static Future<Packet> getServiceData(String serviceCode, SharedData data) async {
    
    var packet = createGetServiceDataPacket(serviceCode);
    List<int> byteList = Serialization.serializeMessage(packet);
    
    data.socket.send(byteList);
    return await data.socket.recvPacket();
  }

  static void services(SharedData data) async {
    data.services = null;
    data.socket.send(Serialization.serializeMessage(createGetAllServicesPacket()));
    var packet = await data.socket.recvPacket();
    
    List<MyService> services = [];
    
    if (packet.data['services'] != null) {
      for (var packet in packet.data['services']) {
        var serviceData = (await getServiceData(packet['connectionCode'], data)).data['values'];
        
        List<Action> actions = [];
        List<Query> queries = [];
        List<Trigger> triggers = [];

        for (var action in serviceData['actions']) {
          actions.add(Deserialize.action(action));
        }
        for (var query in serviceData['queries']) {
          queries.add(Deserialize.query(query));
        }
        for (var trigger in serviceData['triggers']) {
          triggers.add(Deserialize.trigger(trigger));
        }
        
        services.add(MyService(
          id: packet['id'],
          ip: packet['ip'],
          port: packet['port'],
          name: packet['name'],
          userId: packet['uid'],
          connectionCode: packet['connectionCode'],
          actions: actions,
          queries: queries,
          triggers: triggers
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