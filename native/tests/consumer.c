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
    if(mca_get_capabilities() & MCA_CAP_MLDSA65) {
        mca_secret_key_t* secret=NULL;
        mca_public_key_t* public_key=NULL;
        uint8_t signature[MCA_MLDSA65_SIGNATURE_BYTES];
        if(mca_mldsa65_keypair_generate(0,&secret,&public_key)!=0) return 4;
        if(mca_mldsa65_sign(secret,(const uint8_t*)"C consumer",10,NULL,0,signature,sizeof(signature))!=0) return 5;
        if(mca_mldsa65_verify(public_key,(const uint8_t*)"C consumer",10,NULL,0,signature,sizeof(signature))!=0) return 6;
        mca_secret_key_destroy(secret);
        mca_public_key_destroy(public_key);
    }
    return 0;
}
