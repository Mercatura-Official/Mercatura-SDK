// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include "memory.hpp"
#include <crypto/common.h>
#include <crypto/hmac_sha3_384.h>
#include <string_view>
using namespace mercatura::sdk;
namespace {
struct Clean {
    void* value;
    size_t size;
    ~Clean() { memory_cleanse(value,size); }
};
}
extern "C" uint32_t mca_mercaweave_records_mac(const mca_master_seed_t* master,
    const uint8_t* genesis,size_t genesis_length,const uint8_t* metadata,size_t length,
    uint8_t* output,size_t capacity) noexcept
{
    return boundary([&]()->uint32_t {
        valid(master);require(genesis_length==32);range(genesis,genesis_length);
        require(length>=41 && length<=43+4096*1997);range(metadata,length);
        output_buffer(output,capacity,48);
        disjoint(master,sizeof(*master),output,capacity);
        disjoint(master->bytes.data(),32,output,capacity);
        disjoint(genesis,genesis_length,output,capacity);disjoint(metadata,length,output,capacity);
        require(ReadLE32(metadata)==1 && ReadLE32(metadata+4)==1);
        require(std::memcmp(metadata+8,genesis,32)==0,6010);
        size_t count=metadata[40],prefix=41;
        if(count==253) {
            require(length>=43);count=ReadLE16(metadata+41);prefix=43;require(count>=253);
        } else require(count<253);
        require(count<=4096 && length==prefix+count*1997);
        constexpr std::string_view domain{"Mercatura/PQGroupCWalletRecords/v1"};
        CHMAC_SHA3_384 mac(master->bytes.data(),32);Clean clean{&mac,sizeof(mac)};
        std::array<uint8_t,48> result{};
        mac.Write({reinterpret_cast<const uint8_t*>(domain.data()),domain.size()})
            .Write({metadata,length}).Finalize(result);
        std::memcpy(output,result.data(),result.size());return 0;
    });
}
