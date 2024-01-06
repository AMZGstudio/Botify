#include "serializer.hpp"
#ifdef _WIN32
    #include <winsock2.h>
#else
    #include <arpa/inet.h>
#endif

nlohmann::json SerializationManager::to_json(const std::vector<uint8_t> &bytes)
{
    std::string as_string = std::string(bytes.begin(), bytes.end());
    return nlohmann::json::parse(as_string);
}

std::vector<uint8_t> SerializationManager::to_bytes(const nlohmann::json json)
{
    std::string json_as_str = json.dump();
    std::vector<uint8_t> byte_json(json_as_str.begin(), json_as_str.end());

    return byte_json;
}

int SerializationManager::get_message_size(const std::vector<uint8_t>& four_bytes)
{
    uint32_t size = (four_bytes[3] << 24) |
                    (four_bytes[2] << 16) |
                    (four_bytes[1] << 8) |
                    four_bytes[0];
    return static_cast<int>(htonl(size)); // Use htonl to convert from host byte order to network byte order
}