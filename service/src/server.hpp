#pragma once

#include <string>

#define ASIO_STANDALONE
// Include the TCP and JSON libraries
#include <asio.hpp>
#include <asio/ts/buffer.hpp>
#include <asio/ts/internet.hpp>

#include "serializer.hpp"

// a class that talks to the server
class Server 
{
private:
	std::string _ip;
	int _port;
	
	asio::io_context _io_context;
	// A TCP socket that is used to communicate with the server
	asio::ip::tcp::socket _socket;

private:
	std::string _service_connection_id;
	std::string _username;
	std::string _password;

private:
	int connect();
	int disconnect();

	// internal functions to read and write to 
	void send(const std::vector<uint8_t>& bytes);
	std::vector<uint8_t> recv(int size);
    
    nlohmann::json receive_json();
    void send_json(const nlohmann::json json);

public:
	// A constructor that takes an ip address and port number, creates a socket to communicate
    // and then establishes a connection to the server.
	Server(const std::string& ip_address, const int port, const std::string& service_connection_id, const std::string& username, const std::string& password);
	
    // A destructor that disconnects from the server
	~Server();
	
	// this is the thread that will run everything connected to the server.
	// such as authentication, and then listening to the server.
	void thread_actions();
	void start_server_thread();

    // A function that registers the service to the server, this is only called once 
	// it returns the service communication ID
	std::string register_service(const std::string& username, const std::string& password, const std::string& service_name, const nlohmann::json available_actions, const nlohmann::json available_queries, const nlohmann::json available_triggers);
	void sign_in_service(const std::string communication_id);

	// A function that sends a trigger to the server
	void send_trigger(const nlohmann::json& params);

	// A function that sends a query to the server
	void send_query(const std::string& params);

	// is connected to the server
	bool is_connected();
};
