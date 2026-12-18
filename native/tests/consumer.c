/* Copyright (c) 2026 The Mercatura Core developers. MIT license. */
#include <mercatura/mercatura.h>
#include <string.h>
typedef char mca_u32_is_fixed[(sizeof(uint32_t)==4)?1:-1];
typedef char mca_u64_is_fixed[(sizeof(uint64_t)==8)?1:-1];
int main(void) {
    if(mca_get_abi_version()!=MCA_ABI_VERSION) return 1;
    if(strcmp(mca_get_library_version(),"1.0.0-dev")!=0) return 2;
    mca_master_seed_destroy(NULL);
    mca_secret_key_destroy(NULL);
    mca_public_key_destroy(NULL);
    if(!(mca_get_capabilities()&MCA_CAP_SECURE_MEMORY)) {
        mca_master_seed_t* seed=NULL;
        if(mca_master_seed_generate(0,&seed)!=MCA_CAPABILITY_UNAVAILABLE || seed!=NULL) return 3;
    }
    return 0;
}
