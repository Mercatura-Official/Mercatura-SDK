/* Copyright (c) 2026 The Mercatura Core developers. MIT license. */
/* Disposable primitive example: no transaction, wallet, address distribution or funds. */
#include <mercatura/mercatura.h>
#include <stdio.h>
int main(void) {
    mca_secret_key_t* secret=NULL;
    mca_public_key_t* public_key=NULL;
    uint8_t signature[MCA_MLDSA65_SIGNATURE_BYTES];
    const uint8_t message[]="disposable local primitive example";
    uint32_t status;
    if(mca_get_abi_version()!=MCA_ABI_VERSION ||
       (mca_get_capabilities()&(MCA_CAP_MLDSA65|MCA_CAP_OS_RANDOM))!=(MCA_CAP_MLDSA65|MCA_CAP_OS_RANDOM))return 1;
    status=mca_mldsa65_keypair_generate(0,&secret,&public_key);
    if(status==0)status=mca_mldsa65_sign(secret,message,sizeof(message)-1,NULL,0,signature,sizeof(signature));
    if(status==0)status=mca_mldsa65_verify(public_key,message,sizeof(message)-1,NULL,0,signature,sizeof(signature));
    mca_secret_key_destroy(secret);mca_public_key_destroy(public_key);
    if(status!=0){fputs("Native primitive failed; inspect sanitized SDK status.\n",stderr);return 1;}
    puts("PASS: disposable C native primitive round trip");return 0;
}
