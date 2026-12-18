// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include "boundary.hpp"
#include <stdexcept>
int main() {
    using mercatura::sdk::boundary;
    if(boundary([]()->uint32_t { throw std::bad_alloc{}; })!=9007) return 1;
    if(boundary([]()->uint32_t { throw std::runtime_error("sensitive-fixture-discarded"); })!=9009) return 2;
    if(boundary([]()->uint32_t { throw mercatura::sdk::Failure{7002}; })!=7002) return 3;
    return boundary([]()->uint32_t { return 0; });
}
