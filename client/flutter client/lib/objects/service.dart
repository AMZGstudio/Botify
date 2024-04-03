class Action {
  String name;
  List<String>? params;

  Action({required this.name, required this.params});
}

class Query {
  String name;
  List<String>? params;
  String returnType;

  Query({required this.name, required this.params, required this.returnType});
}

class Trigger {
  String name;
  List<String> valueTypes;

  Trigger({required this.name, required this.valueTypes});
}

class MyService {
  int id;
  int userId;

  String name;
  String connectionCode;

  String ip;
  int port;   

  List<Action> actions;
  List<Query> queries;
  List<Trigger> triggers;

  MyService({required this.id, required this.userId, required this.name, required this.connectionCode, required this.ip, required this.port, required this.actions, required this.queries, required this.triggers}); 
}
