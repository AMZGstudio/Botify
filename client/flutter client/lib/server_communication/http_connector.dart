import 'package:http/http.dart' as http;
import 'package:client/server_communication/serialization.dart';
import 'package:flutter/material.dart';

class HttpConnector {
  late final String baseUrl; // Base URL for the server, e.g., 'http://localhost:9090'
  static String? token;
  
  HttpConnector();

  void connect(String url) {
    baseUrl = url;
  }

  // Sending the HTTP POST request
  Future<Packet?> sendPacket(Packet packet) async {
    try {
      String serializedData = Serialization.serializeMessage(packet);
  
      debugPrint(serializedData);  // This will print the JSON you're sending

      final response = await http.post(
        Uri.parse(baseUrl), // Change the endpoint according to your API
        headers: token == null
         ? {"Content-Type": "application/json"}
         : {"Content-Type": "application/json", 'auth-token': token!},
        body: serializedData,
      );

      if (response.statusCode == 200) {
        debugPrint("Packet sent successfully");
        return Serialization.deserializeMessage(response.body);
      } else {
        debugPrint("Failed to send packet. Status: ${response.statusCode}");
        return Serialization.deserializeMessage(response.body);
      }
    } catch (e) {
      debugPrint("Failed to send packet: $e");
      return null;
    }
  }

  // Receiving the HTTP response and deserializing the packet
  /*Future<Packet> recvPacket() async {
    return Packet(1, {});
    
      try {
        final response = await http.get(Uri.parse('$baseUrl/recv')); // Adjust the endpoint accordingly

        if (response.statusCode == 200) {
          Packet packet = Serialization.deserializeMessage(response.body);
          return packet; // Return the packet when successful
        } else {
          debugPrint("Failed to receive packet. Status: ${response.statusCode}");
          
        }
      } catch (e) {
        debugPrint("Error receiving packet: $e");
      }
      
      // Delay before retrying to avoid spamming requests too fast
      await Future.delayed(const Duration(seconds: 1));
    
  }*/

  Future<void> close() async {
    token = null;
    // Not needed for HTTP but can be used to signal server if required.
    debugPrint('Connection closed');
  }
}