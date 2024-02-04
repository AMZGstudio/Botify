import 'dart:convert';
import 'dart:typed_data';

enum Commands {
  login,
  signup,
  authenticate,
  uploadScript,
  getAllScript,
  editScript,
  removeScript,
  activateScript,
  disableScript,
  getServices,
  trigger,
  action,
  isSignedIn,
}

class Packet {
  int code;
  Map<String, dynamic> data;

  Packet(this.code, this.data);
}

Packet createLoginPacket(String username, String password) {
  return Packet(
      Commands.login.index, {"username": username, "password": password});
}

Packet createSignupPacket(String username, String password) {
  return Packet(
      Commands.signup.index, {"username": username, "password": password});
}

Packet createGetAllScriptsPacket() {
  return Packet(Commands.getAllScript.index, {});
}

Packet createGetAllServicesPacket() {
  return Packet(Commands.getServices.index, {});
}

Packet createIsSignedPacket() {
  return Packet(Commands.isSignedIn.index, {});
}

Packet createEditScriptPacket(String scriptName, String scriptCode) {
  return Packet(Commands.editScript.index, {"scriptName": scriptName, "script": scriptCode});
}

Packet createUploadScriptPacket(String scriptName, String scriptCode) {
  return Packet(Commands.uploadScript.index, {"scriptName": scriptName, "script": scriptCode});
}


class Serialization {
  static List<int> serializeMessage(Packet packet) {
    Map<String, dynamic> data = {
      "code": packet.code,
      "data": packet.data,
    };

    String msg = jsonEncode(data);
    List<int> lenInBytes = Uint32List(1)
        .buffer
        .asUint8List(0, Uint32List.bytesPerElement)
        .toList(growable: false);

    lenInBytes[0] = msg.length;
    List<int> dataInBytes = utf8.encode(msg);

    List<int> msgSerialized = lenInBytes + dataInBytes;
    return msgSerialized;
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
