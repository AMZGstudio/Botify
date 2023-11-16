#include "serializer.hpp"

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
    return int((unsigned char)(four_bytes[0]) << 24 |
		(unsigned char)(four_bytes[1]) << 16 |
		(unsigned char)(four_bytes[2]) << 8 |
		(unsigned char)(four_bytes[3]));
}