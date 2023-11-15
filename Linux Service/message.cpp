#pragma once

// Include the TCP and JSON libraries
#include "./nlohmann/json.hpp"
#include "./asio/asio.hpp"
#include "./asio/asio/ts/buffer.hpp"
#include "./asio/asio/ts/internet.hpp"

enum MessageType {
	ACTION = 0,
	QUERY = 1,
	TRIGGER = 2
};

// Define a class that represents your library
class Server {
	// Define some private members
private:
	// A boolean that indicates whether the user is authenticated
	bool _authenticated;
	// A TCP socket that is used to communicate with the server
	asio::ip::tcp::socket _socket;
	// A helper function that writes a message to the socket
	void write_message(const std::string& message);
	// A helper function that reads a message from the socket
	std::string read_message();
	// A helper function that writes a JSON message to the socket
	void write_json(const nlohmann::json& message);
	// A helper function that reads a JSON message from the socket
	nlohmann::json read_json();
	// A helper function that handles the authentication process
	void authenticate(const std::string& username, const std::string& password);

	// Define some public members
public:
	// A constructor that takes an ip address and port number and turns them into a socket
	Server(const std::string& ip_address, const int port, asio::any_io_executor executor);
	// A destructor that disconnects from the server
	~Server();
	// A function that logs in the user to the server
	void login(const std::string& username, const std::string& password, asio::any_io_executor executor);
	// A function that sends an action to the server
	void response_action(const nlohmann::json& params, asio::any_io_executor executor);
	// A function that sends a query to the server
	void response_query(const nlohmann::json& params, asio::any_io_executor executor);
	// A function that sends a trigger to the server
	void send_trigger(const nlohmann::json& params, asio::any_io_executor executor);
};

// Implementation of the Server class

// Constructor that connects to the server
Server::Server(const std::string& ip_address, const int port, asio::any_io_executor executor) : _authenticated(false), _socket(executor) {
	// Create a new TCP resolver and query the server's IP address and port number
	asio::ip::tcp::resolver resolver(_socket.get_executor().context());
	asio::ip::tcp::resolver::results_type endpoints = resolver.resolve(ip_address, std::to_string(port));

	// Connect to the server
	asio::connect(_socket, endpoints);
}

// Destructor that disconnects from the server
Server::~Server() {
	// Close the socket
	_socket.close();
}

// Helper function that writes a JSON message to the socket
void Server::write_json(const nlohmann::json& message) {
	std::string messageToSend = std::to_string(message.dump().size()) + message.dump();
	asio::write(_socket, asio::buffer(messageToSend));
}

// Helper function that reads a JSON message from the socket
nlohmann::json Server::read_json() {
	// Create a buffer to store the message
	asio::streambuf buffer;

	// Read a message from the socket
	asio::read_until(_socket, buffer, '\n');

	// Convert the buffer to a string and parse it as JSON
	std::string message(asio::buffers_begin(buffer.data()), asio::buffers_end(buffer.data()));
	message = message.substr(message.find("{"));
	return nlohmann::json::parse(message);
}


// Helper function that writes a message to the socket
void Server::write_message(const std::string& message) {
	// Write the message to the socket
	std::string messageToSend = std::to_string(message.size()) + message;
	asio::write(_socket, asio::buffer(messageToSend));
}

// Helper function that reads a message from the socket
std::string Server::read_message() {
	// Create a buffer to store the message
	asio::streambuf buffer;

	// Read a message from the socket
	asio::read_until(_socket, buffer, '\n');

	// Convert the buffer to a string and return it
	std::string message(asio::buffers_begin(buffer.data()), asio::buffers_end(buffer.data()));
	return message;
}

// Helper function that handles the authentication process
void Server::authenticate(const std::string& username, const std::string& password) {
	// TODO: Authenticate the user with the server
}

// Function that logs in the user to the server
void Server::login(const std::string& username, const std::string& password, asio::any_io_executor executor) {
	authenticate(username, password);
}

// Function that sends an action to the server
void Server::response_action(const nlohmann::json& params, asio::any_io_executor executor) {
	MessageType code = MessageType::ACTION;
	if (!_authenticated) {
		return;
	}

	// Create a JSON message
	nlohmann::json message;
	message["code"] = code;
	message["data"] = params;

	// Send the message to the server
	write_json(message);

	// Read the response from the server
	nlohmann::json response = read_json();
}

// Function that sends a query to the server
void Server::response_query(const nlohmann::json& params, asio::any_io_executor executor)
{
	MessageType code = MessageType::QUERY;
	if (!_authenticated) {
		return;
	}

	// Create a JSON message
	nlohmann::json message;
	message["code"] = code;
	message["data"] = params;

	// Send the message to the server
	write_json(message);

	// Read the response from the server
	nlohmann::json response = read_json();
}

// Function that sends a trigger to the server
void Server::send_trigger(const nlohmann::json& params, asio::any_io_executor executor)
{
	MessageType code = MessageType::TRIGGER;
	if (!_authenticated) {
		return;
	}

	// Create a JSON message
	nlohmann::json message;
	message["code"] = code;
	message["data"] = params;

	// Send the message to the server
	write_json(message);

	// Read the response from the server
	nlohmann::json response = read_json();

	// TODO: Handle the response from the server
}
