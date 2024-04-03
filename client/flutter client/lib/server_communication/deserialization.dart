

import 'package:client/objects/service.dart';

class Deserialize {
  static Action action(Map<String, dynamic> action) {
    
    String name = action['Name'];
    List<String> params = [];

    if (action['Params'] != null) {
      for (var param in action['Params']) {
        params.add(param);
      }
    }
    
    return Action(name: name,  params: params);
  }

  static Query query(Map<String, dynamic> query) {
    String name = query['Name'];
    String returnType = query['ReturnType'];
    
    List<String> params = [];

    if (query['Params'] != null) {
      for (var param in query['Params']) {
        params.add(param);
      }
    }

    return Query(name: name, params: params, returnType: returnType);
  }

  static Trigger trigger(Map<String, dynamic> trigger) {
    String name = trigger['Name'];
    List<String> valueTypes = [];

    if (trigger['ValueTypes'] != null) {
      for (var valueType in trigger['ValueTypes']) {
        valueTypes.add(valueType);
      }
    }

    return Trigger(name: name, valueTypes: valueTypes);
  }
}