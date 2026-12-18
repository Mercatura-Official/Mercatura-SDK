// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#ifndef MCA_MEMORY_HPP
#define MCA_MEMORY_HPP
#include <mercatura/mercatura.h>
#include "boundary.hpp"
#include <support/cleanse.h>
#include <array>
#include <cstddef>
#include <cstdint>
#include <memory>
#include <cstring>
#include <limits>
namespace mercatura::sdk {
inline void range(const void* pointer,size_t length) {
    require(pointer || length==0);
    require(length<=std::numeric_limits<uintptr_t>::max()-reinterpret_cast<uintptr_t>(pointer));
}
inline void disjoint(const void* first,size_t a,const void* second,size_t b) {
    range(first,a);range(second,b);
    auto x=reinterpret_cast<uintptr_t>(first),y=reinterpret_cast<uintptr_t>(second);
    require(a==0 || b==0 || x+a<=y || y+b<=x);
}
inline void output_buffer(uint8_t* output,size_t capacity,size_t need) {
    range(output,capacity);require(capacity>=need);require(output || need==0);
}
class SecureBytes {
    uint8_t* value_{};
    size_t size_{};
    bool locked_{};
    bool required_{};
public:
    explicit SecureBytes(size_t size,uint32_t flags=0);
    ~SecureBytes() noexcept;
    SecureBytes(const SecureBytes&)=delete;
    SecureBytes& operator=(const SecureBytes&)=delete;
    uint8_t* data() noexcept { return value_; }
    const uint8_t* data() const noexcept { return value_; }
    size_t size() const noexcept { return size_; }
    uint32_t status() const noexcept { return locked_?MCA_MEMORY_LOCKED:0; }
    uint32_t policy() const noexcept { return required_?MCA_REQUIRE_LOCK:0; }
};
inline constexpr uint64_t MASTER_MAGIC=UINT64_C(0x4d43414d41535452);
inline constexpr uint64_t SECRET_MAGIC=UINT64_C(0x4d43415345435254);
inline constexpr uint64_t PUBLIC_MAGIC=UINT64_C(0x4d43415055424c43);
template<class T> void creation_slot(T** output) {
    require(output!=nullptr);range(output,sizeof(*output));require(*output==nullptr);
}
}
// Private definitions of public opaque tags. No layout appears in the C header.
struct mca_master_seed {
    uint64_t magic=mercatura::sdk::MASTER_MAGIC;
    mercatura::sdk::SecureBytes bytes;
    explicit mca_master_seed(uint32_t flags):bytes(32,flags) {}
    ~mca_master_seed() noexcept { magic=0; }
};
struct mca_secret_key {
    uint64_t magic=mercatura::sdk::SECRET_MAGIC;
    mercatura::sdk::SecureBytes bytes;
    std::array<uint8_t,1952> public_bytes{};
    explicit mca_secret_key(uint32_t flags):bytes(4032,flags) {}
    ~mca_secret_key() noexcept { magic=0; }
};
struct mca_public_key {
    uint64_t magic=mercatura::sdk::PUBLIC_MAGIC;
    std::array<uint8_t,1952> bytes{};
    ~mca_public_key() noexcept { memory_cleanse(bytes.data(),bytes.size());magic=0; }
};
namespace mercatura::sdk {
inline void valid(const mca_master_seed* p) { require(p && p->magic==MASTER_MAGIC); }
inline void valid(const mca_secret_key* p) { require(p && p->magic==SECRET_MAGIC); }
inline void valid(const mca_public_key* p) { require(p && p->magic==PUBLIC_MAGIC); }
}
#endif
