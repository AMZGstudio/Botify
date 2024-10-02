

import 'package:client/objects/script.dart';
import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/deserialization.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:flutter/foundation.dart';

enum FetchStatus {none, doFetch, completed }

class Fetch {

  static FetchStatus scriptsStatus = FetchStatus.none;
  static FetchStatus servicesStatus = FetchStatus.none;

  static void scripts(SharedData data) async {
    data.scripts = null;
    var packet = await data.connector.sendPacket(createGetAllScriptsPacket());

    if (packet == null) {
      debugPrint("Failed to send createGetAllScriptsPacket");
      return;
    }
    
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
    return await data.connector.sendPacket(createGetServiceDataPacket(serviceCode)) ?? Packet(Code.fail.index, {});
  }

  static void services(SharedData data) async {
    data.services = null;
    var packet = await data.connector.sendPacket(createGetAllServicesPacket());
    if (packet == null) {
      debugPrint("Failed to send packet to fetch services!");
      return;
    }
    
    List<MyService> services = [];
    
    if (packet.data['services'] != null) {
      for (var packet in packet.data['services']) {
        var serviceData = (await getServiceData(packet['connectionCode'], data)).data['values'];
        
        List<Action> actions = [];
        List<Query> queries = [];
        List<Trigger> triggers = [];

        if (serviceData['actions'] != null) {
          for (var action in serviceData['actions']) {
            actions.add(Deserialize.action(action));
          }
        }
        if (serviceData['queries'] != null) {
        for (var query in serviceData['queries']) {
          queries.add(Deserialize.query(query));
        }
        }
        if (serviceData['triggers'] != null) {
        for (var trigger in serviceData['triggers']) {
          triggers.add(Deserialize.trigger(trigger));
        }
        }
        
        services.add(MyService(
          id: packet['id'],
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