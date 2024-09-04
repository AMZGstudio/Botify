#include "server.hpp"
#include "config_controller.hpp"
#include "device_control.hpp"
#include <iostream>
#include <thread>
#include <string>
#include "logger.hpp"
#include "device_control.hpp"

// Implementation of the Server class

// Constructor that connects to the server
Server::Server(const std::string& ip_address, const int port, const std::string& service_connection_id, const std::string& username, const std::string& password) : _ip(ip_address), _port(port), _io_context(), _socket(_io_context),  _service_connection_id(service_connection_id), _username(username), _password(password)
{
	// Connect to the server
	connect();
}

// Destructor that disconnects from the server
Server::~Server() {
	// Close the socket
	_socket.close();
}

int Server::connect()
{
	Log::message("Connecting to: IP-" + _ip + ", PORT-" + std::to_string(_port));
	try
	{
		// Connect to 127.0.0.1 on port 9090
		_socket.connect(asio::ip::tcp::endpoint(asio::ip::address::from_string(_ip), _port));
		return 0;
	}
	catch(std::exception const& e)
	{
		Log::error(e.what(), __LINE__);

		return 1;
	}
}

int Server::disconnect()
{
	Log::message("Closing socket...");
	
	try
	{
		_socket.close();
		exit(0);
		return 0;
	}
	catch(std::exception const& e)
	{
		Log::error(e.what(), __LINE__);
		exit(1);
		return 1;
	}
}
/* Steps:
	1. Connection
	2. Authentication
	3. Listening
*/

void Server::thread_actions()
{
	try
	{
		// if there is no service_connection_id, then the service should first
		// initiate the pairing sequence, where it will send the username and password
		if (_service_connection_id.empty())
		{
			Log::message("Service isn't registered. Registering now.");
			_service_connection_id = register_service(_username, _password, "Desktop-service", ConfigController::get_all_supported_actions(), ConfigController::get_all_supported_queries(), ConfigController::get_all_supported_triggers());
			Log::message("Received Service connection ID: "+_service_connection_id);
			ConfigController::save_service_id(_service_connection_id);
		}
		else
		{
			Log::message("Service already registered.");
		}

		// use service connection ID
		Log::message("Signing service in to: "+std::string(_service_connection_id));
		// print if service is connected
		sign_in_service(_service_connection_id);

		Log::message("Listening for Actions or Queries...");

		while (true)
		{
			nlohmann::json request = receive_json();
			Log::message("Received request: " + request.dump());		
			
			if (request["code"] == Action)
			{
				nlohmann::json params = request["data"]["params"];
				std::string action = request["data"]["action"];
				DeviceControl::perform_action(action, params);
			}
			if (request["code"] == Query)
			{
				// log for debugging
				Log::message("Received query: " + request.dump());
				nlohmann::json params = request["data"]["params"];
				std::string query = request["data"]["query"];
				std::string response = DeviceControl::perform_query(query, params);
				// print what we got 
				send_query(response);
			}
		}
	}
	catch(const std::exception& e)
	{
		std::cerr << e.what() << '\n';
		MessageBox(NULL, "Error: Botify Server disconnected", "Botify Service Error", MB_ICONERROR);
		disconnect();
	}
}

void Server::start_server_thread()
{
	Log::message("Creating thread for server...");
	std::thread t(&Server::thread_actions, this);
	t.detach();


}

// Helper function that writes a message to the socket
void Server::send(const std::vector<uint8_t>& bytes) {
	// Write the message to the socket
	// log if the server is connected
	// if it is not craete an infinite loop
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
	// std::cout << "Messsage size: " << size << std::endl;
	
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

void Server::sign_in_service(const std::string communication_id)
{
	// log the communication id
	nlohmann::json info;
	info["communication_id"] = communication_id;
	
	// Create a JSON message
	nlohmann::json message;
	message["code"] = SignInService;
	message["data"] = info;

	// Send the message to the server
	send_json(message);
}

std::string Server::register_service(const std::string& username, const std::string& password, const std::string& service_name, const nlohmann::json available_actions, const nlohmann::json available_queries, const nlohmann::json available_triggers)
{
	nlohmann::json user_info;
	user_info["user"] = username;
	user_info["pass"] = password;
	user_info["service_name"] = service_name;
	user_info["available_actions"] = available_actions;
	user_info["available_queries"] = available_queries;
	user_info["available_triggers"] = available_triggers;

	Log::message("Sending:"+user_info.dump());
	
	// Create a JSON message
	nlohmann::json message;
	message["code"] = RegisterService;
	message["data"] = user_info;

	// Send the message to the server
	send_json(message);

	nlohmann::json response = receive_json();
	if (response["code"] == 0)
	{
		Log::error("Username and password are false", __LINE__);
		MessageBox(NULL, "Error: Saved username and password are invalid!", "Botify Service Error", MB_ICONERROR);
		exit(1);
	}
	return response["data"]["communication_id"];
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
}

// Function that sends a query to the server
void Server::send_query(const std::string& result)
{	
	// Create a JSON message
	nlohmann::json value;
	value["value"] = result;

	nlohmann::json message;
	message["code"] = Query;
	message["data"] = value;

	// Send the message to the server
	Log::message("Sending query response: "+message.dump());
	send_json(message); 
}


// is connected to the server
bool Server::is_connected()
{
	return _socket.is_open();
}