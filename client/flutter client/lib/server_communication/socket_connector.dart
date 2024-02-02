import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'package:client/server_communication/serialization.dart';

class SocketConnector {
  late Socket _socket;
  late StreamController<List<int>> _dataStreamController;
  final List<int> _buffer = [];

  SocketConnector() {
    _dataStreamController = StreamController<List<int>>.broadcast();
  }

  Future<void> connect() async {
    try {
      _socket = await Socket.connect('127.0.0.1', 8080);
      print(
          'Connected to ${_socket.remoteAddress.address}:${_socket.remotePort}');
      _startListening();
    } catch (e) {
      print('Error connecting to socket: $e');
    }
  }

  void _startListening() {
    _socket.listen((List<int> event) {
      // Received data
      _buffer.addAll(event);
      _dataStreamController.add(_buffer.toList());
    }, onError: (dynamic e) {
      // Error handling for incoming data
      print('Error receiving data: $e');
    }, onDone: () {
      // Handling when the socket connection is closed
      print('Socket connection closed');
      _dataStreamController.close();
    });
  }

  void send(List<int> byteList) {
    Uint8List bytes = Uint8List.fromList(byteList);
    _socket.add(bytes);
  }

  Future<List<int>> recv(int length) async {
    try {
      while (_buffer.length < length) {
        await _dataStreamController.stream.first;
      }

      final List<int> result = _buffer.sublist(0, length);
      _buffer.removeRange(0, length);
      return result;
    }
    catch (e) {
      print(e);
      return [];
    }
  }

  Future<Packet> recvPacket() async {
    var lengthBytes = await recv(4);
    var length = Serialization.deserializeLength(lengthBytes);

    var messageBytes = await recv(length);
    var message = Serialization.deserializeMessage(messageBytes);

    return message;
  }

  void close() {
    _socket.close();
    print('Socket closed');
  }
}
