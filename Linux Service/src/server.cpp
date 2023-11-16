#include "server.hpp"
#include <iostream>
#include <thread>

// Implementation of the Server class

// Constructor that connects to the server
Server::Server(const std::string& ip_address, const int port) : _io_context(), _socket(_io_context)
{
	_ip = ip_address;
	_port = port;
}

// Destructor that disconnects from the server
Server::~Server() {
	// Close the socket
	_socket.close();
}

int Server::connect()
{
	try 
	{
		// Connect to 127.0.0.1 on port 9090
		_socket.connect(asio::ip::tcp::endpoint(asio::ip::address::from_string(_ip), _port));
		return 0;
	}
	catch(std::exception const& e)
	{
		std::cerr << "Exception: " << e.what() << std::endl;
		return 1;
	}
}

void Server::thread_actions()
{
	/* Steps:
	1. Connection
	2. Authentication
	3. Listening
	*/

	if (Server::connect() != 0) {
		std::cerr << "Failed, aborting now." << std::endl;
		return;
	}

	std::string text = "Hello there!";
	send_json(std::vector<uint8_t>(text.begin(), text.end()));

	while (true)
	{
		//TODO: Implement listening



	}
}

void Server::start_server_thread()
{
	std::cout << "Creating thread for server..." << std::endl;
	std::thread t(&Server::thread_actions, this);
	t.detach();
}

// Helper function that writes a message to the socket
void Server::send(const std::vector<uint8_t>& bytes) {
	// Write the message to the socket
	asio::write(_socket, asio::buffer(bytes));
}

// Helper function that reads a message from the socket
std::vector<uint8_t> Server::recv(int size) {
	asio::streambuf buffer;
	asio::read(_socket, buffer, asio::transfer_exactly(size));
	return std::vector<uint8_t>(asio::buffers_begin(buffer.data()), asio::buffers_end(buffer.data()));
}

nlohmann::json Server::receive_json()
{
	int size = SerializationManager::get_message_size(recv(4));
	std::cout << "Messsage size: " << size << std::endl;
	
    return SerializationManager::to_json(recv(size));
}

void Server::send_json(const nlohmann::json json)
{
	std::vector<uint8_t> response;
	std::vector<uint8_t> json_bytes = SerializationManager::to_bytes(json);
    
    // convert the the length of message to bytes and then push it back
    for (int i = 0; i < (int)sizeof(int); i++)
	{
        uint8_t byte = ((json_bytes.size() >> (i * 8)) & 0xFF);
		response.push_back(byte);
	}

    // push back the json string
    response.insert(response.end(), json_bytes.begin(), json_bytes.end());

	send(response);
}

// Function that sends an action to the server
void Server::action_response(const nlohmann::json& params) {
	
	// Create a JSON message
	nlohmann::json message;
	message["code"] = ActionRespose;
	message["data"] = params;

	// Send the message to the server
	send_json(message);
}

// Function that sends a query to the server
void Server::query_response(const nlohmann::json& params)
{
	// Create a JSON message
	nlohmann::json message;
	message["code"] = QueryResponse;
	message["data"] = params;

	// Send the message to the server
	send_json(message);
}

// Function that sends a trigger to the server
void Server::send_trigger(const nlohmann::json& params)
{
	// Create a JSON message
	nlohmann::json message;
	message["code"] = Trigger;
	message["data"] = params;

	// Send the message to the server
	send_json(message);

	// Read the response from the server
	nlohmann::json response = receive_json();

	// TODO: Handle the response from the server
}
