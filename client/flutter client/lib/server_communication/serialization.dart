import 'dart:convert';

enum Code {
  success,
  fail,

  action,
  trigger,

  login,
  signup,

  getAllScripts,
  uploadScript,
  removeScript,
  activateScript,
  disableScript,
  editScript,
  renameScript,

  getServices,
  getScriptOutput,
  getServiceData,
  removeService,
}

class Packet {
  int code;
  Map<String, dynamic> data;

  Packet(this.code, this.data);
}

Packet createLoginPacket(String username, String password) {
  return Packet(Code.login.index, {"username": username, "password": password});
}

Packet createSignupPacket(String username, String password) {
  return Packet(
      Code.signup.index, {"username": username, "password": password});
}

Packet createGetAllScriptsPacket() {
  return Packet(Code.getAllScripts.index, {});
}

Packet createGetAllServicesPacket() {
  return Packet(Code.getServices.index, {});
}

Packet createUploadScriptPacket(String scriptName, String scriptCode) {
  return Packet(Code.uploadScript.index,
      {"scriptName": scriptName, "scriptCode": scriptCode});
}

Packet createEditScriptPacket(int scriptId, String scriptCode) {
  return Packet(Code.editScript.index,
      {"scriptId": scriptId.toString(), "scriptCode": scriptCode});
}

Packet createDeleteScriptPacket(int scriptId) {
  return Packet(Code.removeScript.index, {"scriptId": scriptId.toString()});
}

Packet createDisableScriptPacket(int scriptId) {
  return Packet(Code.disableScript.index, {"scriptId": scriptId.toString()});
}

Packet createActivateScriptPacket(int scriptId) {
  return Packet(Code.activateScript.index, {"scriptId": scriptId.toString()});
}

Packet createGetScriptOutputPacket(int scriptId) {
  return Packet(Code.getScriptOutput.index, {"scriptId": scriptId.toString()});
}

Packet createRenameScriptPacket(int scriptId, String newName) {
  return Packet(Code.renameScript.index, {"scriptId": scriptId.toString(), "name": newName});
}

Packet createGetServiceDataPacket(String serviceCode) {
  return Packet(Code.getServiceData.index, {"serviceCode": serviceCode});
}

Packet createDeleteServicePacket(String serviceCode) {
  return Packet(Code.removeService.index, {"serviceCode": serviceCode});
}


//Packet createIsSignedPacket() {
//  return Packet(Commands.isSignedIn.index, {});
//}


class Serialization {
  static String serializeMessage(Packet packet) {
    Map<String, dynamic> data = {
      "code": packet.code,
      "data": packet.data,
    };

    return jsonEncode(data);
  }

  static Packet deserializeMessage(String messageData) {

    Map<String, dynamic> messageDict = jsonDecode(messageData);

    return Packet(messageDict['code'], messageDict['data']);
  }
}

/*class Serialization {
  static List<int> serializeMessage(Packet packet) {
    Map<String, dynamic> data = {
      "code": packet.code,
      "data": packet.data,
    };

    String msg = jsonEncode(data);
    List<int> lenInBytes = Uint8List.fromList(encodeLength(msg.length));
    List<int> dataInBytes = utf8.encode(msg);

    List<int> msgSerialized = lenInBytes + dataInBytes;
    return msgSerialized;
  }

  static List<int> encodeLength(int length) {
    List<int> bytes = List.generate(4, (index) {
      int shift = 8 * index;
      return (length >> shift) & 0xFF;
    });

    return bytes;
  }

  static int deserializeLength(List<int> lengthBytes) {
    int msgLen = lengthBytes[3] +
        (lengthBytes[2] << 8) +
        (lengthBytes[1] << 16) +
        (lengthBytes[0] << 24);

    return msgLen;
  }

  static Packet deserializeMessage(List<int> messageData) {
    String data = utf8.decode(messageData, allowMalformed: true);

    Map<String, dynamic> messageDict = jsonDecode(data);

    return Packet(messageDict['code'], messageDict['data']);
  }
}
*/