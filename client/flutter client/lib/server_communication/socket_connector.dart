import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'package:client/server_communication/serialization.dart';
import 'package:flutter/material.dart';

class SocketConnector {
  late Socket _socket;
  bool isOpen = false;
  late StreamController<List<int>> _dataStreamController;
  final List<int> _buffer = [];

  SocketConnector() {
    _dataStreamController = StreamController<List<int>>.broadcast();
    
  }

  Future<bool> connect(String ip, int port) async {
    try {
      
      _socket = await Socket.connect(ip, port);
      debugPrint(
          'Connected to ${_socket.remoteAddress.address}:${_socket.remotePort}');
      isOpen = true;
      _startListening();
      return true;

    } catch (e) {
      debugPrint("Failed to connect to the server");
      return false;
    }
  }

  void _startListening() {
    _socket.listen((List<int> event) {
      // Received data
      _buffer.addAll(event);
      _dataStreamController.add(_buffer.toList());
    }, onError: (dynamic e) {
      // Error handling for incoming data
      debugPrint('Error receiving data: $e');
    }, onDone: () {
      isOpen = false;
      // Handling when the socket connection is closed
      debugPrint('Socket connection closed');
      _dataStreamController.close();
    });
  }

  void send(List<int> byteList) async {
    while (!isOpen) {
      await Future.delayed(const Duration(milliseconds: 10));
    }
    Uint8List bytes = Uint8List.fromList(byteList);
    _socket.add(bytes);
    
  }

  Future<List<int>> recv(int length) async {
    while (!isOpen) {
      await Future.delayed(const Duration(milliseconds: 10));
    }
    try {
      while (_buffer.length < length) {
        await _dataStreamController.stream.first;
      }

      final List<int> result = _buffer.sublist(0, length);
      _buffer.removeRange(0, length);
      return result;
    }
    catch (e) {
      debugPrint(e.toString());
      return List.generate(length, (index) => 0);
    }
  }

  Future<Packet> recvPacket() async {
    var lengthBytes = await recv(4);
    
    var length = Serialization.deserializeLength(lengthBytes);

    var messageBytes = await recv(length);

    var message = Serialization.deserializeMessage(messageBytes);

    return message;
  }

  Future<void> close() async {
    try {
      await _socket.close();

    } catch (e) {
      //print(e);
    }
    debugPrint('Socket closed');
  }
}
