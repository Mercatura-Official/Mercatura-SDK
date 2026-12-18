// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include <mercatura/mercatura.h>
#include <type_traits>
static_assert(std::is_same_v<decltype(mca_get_abi_version()),uint32_t>);
static_assert(std::is_same_v<decltype(mca_get_capabilities()),uint64_t>);
static_assert(noexcept(mca_get_abi_version()));
static_assert(noexcept(mca_mldsa65_verify(nullptr,nullptr,0,nullptr,0,nullptr,0)));
int main() {
    auto result=mca_mldsa65_verify(nullptr,nullptr,0,nullptr,0,nullptr,0);
    return result==MCA_SUCCESS || result==MCA_INVALID_SIGNATURE;
}
