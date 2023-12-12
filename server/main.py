import socket
import json
import enum
import struct

class Command(enum.Enum):
    LOGIN = enum.auto()
    SIGNUP = enum.auto()
    AUTHENTICATE = enum.auto()
    UPLOAD_SCRIPT = enum.auto()
    GET_SCRIPT = enum.auto()
    GET_SCRIPT_LIST = enum.auto()
    EDIT_SCRIPT = enum.auto()
    REMOVE_SCRIPT = enum.auto()
    ACTIVATE_SCRIPT = enum.auto()
    DISABLE_SCRIPT = enum.auto()
    TRIGGER = enum.auto()
    ACTION = enum.auto()

# create a function that serializes a message by header and dict
def serialize_message(code, dict):
    # Create a new dict with the header and the original dict
    message_dict = {"code": code, "data": dict}
    # Convert the new dict to JSON
    message_json = json.dumps(message_dict)
    # Encode the JSON message to bytes
    message_bytes = message_json.encode('utf-8')
    # Get the length of the JSON message in bytes
    length = len(message_bytes)
    # Pack the length into 4 bytes
    length_packed = struct.pack('!I', length)
    # Create the message
    message = length_packed + message_bytes
    # Return the message
    return message

# create a function that deserializes a message
def deserialize_message(message):
    # Get the length of the JSON message
    length = struct.unpack('!I', message[:4])[0]
    # Get the JSON message
    json_message = message[4:4 + length]
    # Convert the JSON message to a dict
    message_dict = json.loads(json_message)
    # Return the header and the dict
    return message_dict['code'], message_dict['data']

def get_script_code():
    script = ""

    print("write your script, when you finish write two empty lines")

    while True:
        line = input()
        if line == "":
            break
        script += line + "\n"

    return script

def main():
    # create a socket
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    # connect to the server
    s.connect(("127.0.0.1", 8080))

    # create a menu
    while True:
        choice = input("1 - login\n2 - signup\n3 - upload script\n4 - remove script\n5 - edit script\nelse - exit\n")
        if choice == "1":
            # we want to login
            username = input("username: ")
            password = input("password: ")
            request = serialize_message(Command.LOGIN.value-1, {"username": username, "password": password})
            # send the request
            print(request)
            s.send(request)
            # get the response
            response = s.recv(1024)
            # decentralize the response
            header, dict = deserialize_message(response)
            # print the response
            print(dict)

        elif choice == "2":
            # we want to signup
            username = input("username: ")
            password = input("password: ")
            request = serialize_message(Command.SIGNUP.value-1, {"username": username, "password": password})
            # send the request
            print(request)
            s.send(request)
            # get the response
            response = s.recv(1024)
            # decentralize the response
            header, dict = deserialize_message(response)
            # print the response
            print(dict)

        elif choice == "3":
            # we want to upload a script
            script_name = input("script name: ")
            script = get_script_code()
            request = serialize_message(Command.UPLOAD_SCRIPT.value-1, {"scriptName": script_name, "script": script})
            # send the request
            print(request)
            s.send(request)
            # get the response
            response = s.recv(1024)
            # decentralize the response
            header, dict = deserialize_message(response)
            # print the response
            print(dict)

        elif choice == "4":
            # we want to get a script
            script_name = input("script name: ")
            request = serialize_message(Command.REMOVE_SCRIPT.value-1, {"scriptName": script_name})
            
            # send the request
            print(request)
            s.send(request)
            # get the response
            response = s.recv(1024)
            header, dict = deserialize_message(response)
            # print the response
            print(dict)

        elif choice == "5":
            script_name = input("script name: ")
            script = get_script_code()
            
            request = serialize_message(Command.UPLOAD_SCRIPT.value-1, {"scriptName": script_name, "script": script})

            print(request)
            s.send(request)

            response = s.recv(1024)
            header, dict = deserialize_message(response)
            print(dict)

        else:
            # we want to exit
            break

if __name__ == '__main__':
    main()