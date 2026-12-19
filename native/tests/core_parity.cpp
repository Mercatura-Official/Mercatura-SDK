// Copyright (c) 2026 The Mercatura Core developers. MIT license.
// Compiles against unmodified pinned Core; no daemon, wallets or private logs.
#include <mercatura/mercatura.h>
#include <crypto/mercatura_mldsa.h>
#include <crypto/mercatura_pqderive.h>
#include <crypto/mercatura_pqhash.h>
#include <crypto/hkdf_sha3_384.h>
#include <crypto/hmac_sha3_384.h>
#include <crypto/sha256.h>
#include <script/pqgroup.h>
#include <script/interpreter.h>
#include <wallet/pqportable.h>
#include <support/cleanse.h>
#include <cassert>
#include <cstring>
#include <string_view>
#include <cstdio>
#include <charconv>
#include <bech32.h>
#include <util/strencodings.h>
#include <string>
#include <iostream>
int main(int argc,char** argv){
    if(argc==2 && std::string_view(argv[1])=="--sdk7-transaction"){
        // Public synthetic containers only. This reconstructs/compares layout;
        // it deliberately makes no signature-authorization or mempool claim.
        auto integer=[](size_t count,uint64_t& value){
            std::array<uint8_t,8> bytes{};std::cin.read(reinterpret_cast<char*>(bytes.data()),count);
            if(!std::cin)return false;value=0;for(size_t i=0;i<count;++i)value|=static_cast<uint64_t>(bytes[i])<<(8*i);return true;
        };
        uint64_t length=0,count=0;if(!integer(4,length) || length<10 || length>400000)return 1;
        std::vector<uint8_t> raw(length);std::cin.read(reinterpret_cast<char*>(raw.data()),raw.size());
        mercaweave::B32 genesis{};std::cin.read(reinterpret_cast<char*>(genesis.data()),genesis.size());
        if(!std::cin || !integer(4,count) || count==0 || count>1000)return 1;
        std::vector<CTxOut> spent;spent.reserve(count);
        for(uint64_t i=0;i<count;++i){
            uint64_t amount=0;if(!integer(8,amount) || amount>INT64_MAX)return 1;
            std::array<uint8_t,34> script{};std::cin.read(reinterpret_cast<char*>(script.data()),script.size());if(!std::cin)return 1;
            spent.emplace_back(static_cast<int64_t>(amount),CScript(script.begin(),script.end()));
        }
        if(std::cin.peek()!=std::char_traits<char>::eof())return 1;
        try{
            auto tx=mercaweave::DecodeTransaction(raw);auto mapping=mercaweave::Reconstruct(tx,spent);
            mercaweave::Statistics stats;mercaweave::CheckOwnership(mapping,spent,genesis,stats);
            auto sizes=mercaweave::Measure(tx);auto manifest=mercaweave::Manifest(mapping);
            auto hashes=mercaweave::TransactionHashes(tx,spent,genesis,mapping);
            std::array<uint8_t,32> components_hash{},final_hash{};CSHA256 components_sha,final_sha;
            for(const auto* part:{&hashes.prev,&hashes.amount,&hashes.script,&hashes.sequence,&hashes.output,&hashes.tx,&hashes.manifest})components_sha.Write(part->data(),part->size());
            components_sha.Finalize(components_hash.data());
            for(const auto& group:mapping.groups){auto digest=mercaweave::Digest(genesis,hashes,group);final_sha.Write(digest.data(),digest.size());}
            final_sha.Finalize(final_hash.data());
            PrecomputedTransactionData cache;cache.Init(tx,std::vector<CTxOut>(spent),true);
            uint256 standard_genesis;std::copy(genesis.begin(),genesis.end(),standard_genesis.begin());
            std::array<uint8_t,32> standard_hash{};CSHA256 standard_sha;
            for(uint32_t i=0;i<tx.vin.size();++i){
                int version=0;std::vector<uint8_t> program;
                if(spent[i].scriptPubKey.IsWitnessProgram(version,program) && version==2){
                    MercaturaPQHash384 digest{};if(!ComputeMercaturaPQAuthDigestV1(digest,tx,i,standard_genesis,cache))return 1;
                    standard_sha.Write(digest.data(),digest.size());
                }
            }
            standard_sha.Finalize(standard_hash.data());
            auto non_v3=[&](const CMutableTransaction& checked,const std::vector<CTxOut>& context,const mercaweave::B32&,uint32_t index){
                int version=0;std::vector<uint8_t> program;ScriptError error{};
                if(index>=context.size() || !context[index].scriptPubKey.IsWitnessProgram(version,program) || version!=2 || !CheckMercaturaPQWitnessStructureV1(checked.vin[index].scriptWitness,program,false,&error))return false;
                MercaturaPQHash384 digest{};if(!ComputeMercaturaPQAuthDigestV1(digest,checked,index,standard_genesis,cache))return false;
                const auto& witness=checked.vin[index].scriptWitness.stack;constexpr std::string_view tag{"Mercatura/PQAuth/v1"};
                return mercatura_mldsa65_verify(witness[0].data(),witness[0].size(),digest.data(),digest.size(),reinterpret_cast<const uint8_t*>(tag.data()),tag.size(),witness[1].data(),witness[1].size())!=0;
            };
            auto verification=mercaweave::Verify(tx,spent,genesis,non_v3);
            auto stripped=mercaweave::Wire(tx,false);std::array<uint8_t,32> wire_hash{},manifest_hash{};
            CSHA256().Write(stripped.data(),stripped.size()).Finalize(wire_hash.data());
            CSHA256().Write(manifest.data(),manifest.size()).Finalize(manifest_hash.data());
            std::printf("{\"total\":%zu,\"stripped\":%zu,\"weight\":%zu,\"fee_bytes\":%zu,\"group_cost\":%zu,\"groups\":%zu,\"grouped_inputs\":%zu,\"stripped_sha256\":\"",sizes.total,sizes.stripped,sizes.weight,sizes.fee_bytes,4*mapping.groups.size()+mapping.inputs,mapping.groups.size(),mapping.inputs);
            for(auto byte:wire_hash)std::printf("%02x",static_cast<unsigned>(byte));std::printf("\",\"manifest_sha256\":\"");
            for(auto byte:manifest_hash)std::printf("%02x",static_cast<unsigned>(byte));std::printf("\",\"components_sha256\":\"");
            for(auto byte:components_hash)std::printf("%02x",static_cast<unsigned>(byte));std::printf("\",\"final_sha256\":\"");
            for(auto byte:final_hash)std::printf("%02x",static_cast<unsigned>(byte));std::printf("\",\"standard_sha256\":\"");
            for(auto byte:standard_hash)std::printf("%02x",static_cast<unsigned>(byte));std::printf("\",\"signatures_valid\":%s}\n",verification.valid?"true":"false");return 0;
        }catch(const std::exception&){return 1;}
    }
    if(argc==3 && std::string_view(argv[1])=="--sdk7-address"){
        std::array<uint8_t,2016> input{};
        std::cin.read(reinterpret_cast<char*>(input.data()),input.size());
        if(!std::cin || std::cin.peek()!=std::char_traits<char>::eof())return 1;
        mercaweave::B32 genesis{},nonce{};std::copy_n(input.begin(),32,genesis.begin());
        std::copy_n(input.begin()+1984,32,nonce.begin());
        auto commitment=mercaweave::Commitment(genesis,{input.data()+32,1952},nonce);
        std::vector<uint8_t> data{3};if(!ConvertBits<8,5,true>([&](uint8_t x){data.push_back(x);},commitment.begin(),commitment.end()))return 1;
        auto address=bech32::Encode(bech32::Encoding::BECH32M,argv[2],data);std::puts(address.c_str());return 0;
    }
    if(argc==4 && std::string_view(argv[1])=="--sdk7-record-container"){
        if(std::strlen(argv[2])!=64)return 1;
        wallet::PQGroupRecords records;
        for(size_t i=0;i<32;++i){unsigned byte=0;auto r=std::from_chars(argv[2]+i*2,argv[2]+i*2+2,byte,16);if(r.ec!=std::errc{} || r.ptr!=argv[2]+i*2+2)return 1;records.genesis[i]=static_cast<uint8_t>(byte);}
        uint32_t count=0;auto end=argv[3]+std::strlen(argv[3]);auto result=std::from_chars(argv[3],end,count);
        if(result.ec!=std::errc{} || result.ptr!=end || count==0 || count>4096)return 1;
        for(uint32_t i=0;i<count;++i){wallet::PQGroupRecord row;row.group=i/64;row.address=i%64;for(size_t j=0;j<4;++j)row.nonce[j]=static_cast<uint8_t>(i>>(j*8));records.issued.push_back(row);}
        auto payload=mercaweave::SerializeBytes(records);
        std::vector<uint8_t> container(wallet::pqportable::GROUP_HEADER_SIZE+payload.size());
        std::copy(wallet::pqportable::GROUP_MAGIC.begin(),wallet::pqportable::GROUP_MAGIC.end(),container.begin());
        for(size_t i=0;i<4;++i)container[8+i]=static_cast<uint8_t>(wallet::pqportable::FORMAT_VERSION>>(i*8));
        std::copy(payload.begin(),payload.end(),container.begin()+wallet::pqportable::GROUP_HEADER_SIZE);
        std::array<uint8_t,32> hash{};CSHA256().Write(container.data(),container.size()).Finalize(hash.data());
        for(auto byte:hash)std::printf("%02x",static_cast<unsigned>(byte));std::puts("");return 0;
    }
    if(argc==4 && std::string_view(argv[1])=="--sdk6-encode"){
        if(std::strlen(argv[3])!=64)return 1;
        std::array<uint8_t,32> program{};
        for(size_t i=0;i<32;++i){unsigned byte=0;auto result=std::from_chars(argv[3]+i*2,argv[3]+i*2+2,byte,16);if(result.ec!=std::errc{} || result.ptr!=argv[3]+i*2+2)return 1;program[i]=static_cast<uint8_t>(byte);}
        std::vector<uint8_t> data{2};if(!ConvertBits<8,5,true>([&](uint8_t x){data.push_back(x);},program.begin(),program.end()))return 1;
        auto encoded=bech32::Encode(bech32::Encoding::BECH32M,argv[2],data);std::puts(encoded.c_str());return 0;
    }
    if(argc>1){
        if(argc!=6 || std::string_view(argv[1])!="--sdk6-key" || std::strlen(argv[2])!=64)return 1;
        std::array<uint8_t,32> master{},genesis{},digest{};
        for(size_t i=0;i<32;++i){
            unsigned byte=0;auto result=std::from_chars(argv[2]+i*2,argv[2]+i*2+2,byte,16);
            if(result.ec!=std::errc{} || result.ptr!=argv[2]+i*2+2)return 1;
            master[i]=static_cast<uint8_t>(i);genesis[i]=static_cast<uint8_t>(byte);
        }
        uint32_t coordinate[3]{};
        for(int i=0;i<3;++i){auto end=argv[i+3]+std::strlen(argv[i+3]);auto result=std::from_chars(argv[i+3],end,coordinate[i]);if(result.ec!=std::errc{} || result.ptr!=end)return 1;}
        if(coordinate[1]>1)return 1;
        uint256 network;std::memcpy(network.begin(),genesis.data(),32);
        auto seed=DeriveMercaturaPQChildSeed(master,network,coordinate[0],static_cast<uint8_t>(coordinate[1]),coordinate[2]);
        if(!seed)return 1;
        std::array<uint8_t,1952> pk{};std::array<uint8_t,4032> sk{};
        bool ok=mercatura_mldsa65_keypair_from_seed(pk.data(),pk.size(),sk.data(),sk.size(),seed->data(),seed->size());
        memory_cleanse(sk.data(),sk.size());memory_cleanse(seed->data(),seed->size());memory_cleanse(master.data(),master.size());
        if(!ok)return 1;
        CSHA256().Write(pk.data(),pk.size()).Finalize(digest.data());
        for(auto byte:digest)std::printf("%02x",static_cast<unsigned>(byte));std::puts("");return 0;
    }
    std::array<uint8_t,32> master{},genesis{},rnd{};for(size_t i=0;i<32;++i){master[i]=static_cast<uint8_t>(i);genesis[i]=static_cast<uint8_t>(31-i);rnd[i]=static_cast<uint8_t>(i+1);}
    uint256 network;std::memcpy(network.begin(),genesis.data(),32);
    mca_master_seed_t* m=nullptr;assert(mca_master_seed_import(master.data(),32,0,&m)==0);
    size_t cases=0;
    for(bool group:{false,true})for(uint32_t purpose=0;purpose<(group?3u:2u);++purpose)for(uint32_t index:{0u,1u,0xffffffffu}){
        std::array<uint8_t,32> seed{};
        if(group)seed=mercaweave::Derive(master,genesis,0xffffffffu,static_cast<uint8_t>(purpose),index,std::nullopt);
        else{auto value=DeriveMercaturaPQChildSeed(master,network,0xffffffffu,static_cast<uint8_t>(purpose),index);assert(value);seed=*value;memory_cleanse(value->data(),32);}
        std::array<uint8_t,1952> core_pk{},sdk_pk{};std::array<uint8_t,4032> core_sk{};
        assert(mercatura_mldsa65_keypair_from_seed(core_pk.data(),1952,core_sk.data(),4032,seed.data(),32));
        mca_secret_key_t* sk=nullptr;mca_public_key_t* pk=nullptr;
        auto f=group?mca_mercaweave_keypair_derive:mca_standard_keypair_derive;
        assert(f(m,genesis.data(),32,0xffffffffu,purpose,index,0,&sk,&pk)==0);
        assert(mca_public_key_export(pk,sdk_pk.data(),1952)==0);assert(sdk_pk==core_pk);
        std::string_view ctx=group?(purpose==2?"Mercatura/PQGroupMonitoring/v1":"Mercatura/PQGroupAuth/v1"):"Mercatura/PQAuth/v1";auto cp=reinterpret_cast<const uint8_t*>(ctx.data());
        std::array<uint8_t,3309> sig{};
        assert(mca_mldsa65_sign(sk,master.data(),32,cp,ctx.size(),sig.data(),sig.size())==0);
        assert(mercatura_mldsa65_verify(sig.data(),sig.size(),master.data(),32,cp,ctx.size(),core_pk.data(),1952));
        assert(mercatura_mldsa65_sign(sig.data(),sig.size(),master.data(),32,cp,ctx.size(),rnd.data(),32,core_sk.data(),4032));
        assert(mca_mldsa65_verify(pk,master.data(),32,cp,ctx.size(),sig.data(),sig.size())==0);
        sig[3308]^=0x80;assert(mca_mldsa65_verify(pk,master.data(),32,cp,ctx.size(),sig.data(),sig.size())==7007);
        assert(!mercatura_mldsa65_verify(sig.data(),sig.size(),master.data(),32,cp,ctx.size(),core_pk.data(),1952));
        if(group){
            auto nonce=mercaweave::Derive(master,genesis,0xffffffffu,static_cast<uint8_t>(purpose),index,0xffffffffu);
            std::array<uint8_t,32> sdk_nonce{},commitment{};
            assert(mca_mercaweave_address_nonce(m,genesis.data(),32,0xffffffffu,purpose,index,0xffffffffu,sdk_nonce.data(),32)==0);assert(nonce==sdk_nonce);
            auto expected=mercaweave::Commitment(genesis,core_pk,nonce);
            assert(mca_mercaweave_key_commitment(pk,genesis.data(),32,nonce.data(),32,commitment.data(),32)==0);assert(expected==commitment);
        }
        memory_cleanse(seed.data(),seed.size());memory_cleanse(core_sk.data(),core_sk.size());mca_secret_key_destroy(sk);mca_public_key_destroy(pk);++cases;
    }
    assert(!DeriveMercaturaPQChildSeed(master,network,0,2,0));
    for(std::string_view tag:{"Mercatura/PQAuth/v1/Final","Mercatura/PQGroupAuth/v1/Manifest","Mercatura/PQGroupAuth/v1/Final"}){
        auto expected=PQH384(tag,master);std::array<uint8_t,48> out{};
        assert(mca_pqh384(reinterpret_cast<const uint8_t*>(tag.data()),tag.size(),master.data(),32,out.data(),48)==0);assert(expected==out);
    }
    std::array<uint8_t,32> hash{},expected{};CSHA256().Write(master.data(),32).Finalize(expected.data());
    assert(mca_sha256(master.data(),32,hash.data(),32)==0);assert(hash==expected);
    std::array<uint8_t,48> h{},e{};SHA3_384().Write(master).Finalize(e);assert(mca_sha3_384(master.data(),32,h.data(),48)==0);assert(h==e);
    CHKDF_HMAC_SHA3_384_L32(master,genesis).Expand32(rnd,expected);assert(mca_hkdf_sha3_384(master.data(),32,genesis.data(),32,rnd.data(),32,hash.data(),32,32)==0);assert(hash==expected);
    // Exact unmodified Core portable encoders/decoders, including highwater fields.
    wallet::pqportable::SeedMetadata seed_meta{genesis,3,17,29};
    auto seed_record=wallet::pqportable::EncodeSeed(seed_meta,master);
    std::array<uint8_t,144> sdk_seed{};std::array<uint8_t,12> metadata{3,0,0,0,17,0,0,0,29,0,0,0};
    assert(mca_portable_export(m,1,genesis.data(),32,metadata.data(),12,sdk_seed.data(),144,1)==0);
    assert(std::equal(seed_record.begin(),seed_record.end(),sdk_seed.begin()));
    assert(wallet::pqportable::DecodeSeed(sdk_seed,genesis).value().metadata==seed_meta);
    mca_master_seed_t* recovered=nullptr;std::array<uint8_t,12> recovered_meta{};
    assert(mca_portable_import(1,genesis.data(),32,seed_record.data(),seed_record.size(),0,&recovered,recovered_meta.data(),12)==0 && recovered_meta==metadata);mca_master_seed_destroy(recovered);recovered=nullptr;
    mca_secret_key_t* portable_sk=nullptr;mca_public_key_t* portable_pk=nullptr;
    assert(mca_master_seed_keypair(m,0,&portable_sk,&portable_pk)==0);std::array<uint8_t,32> portable_commitment{};assert(mca_standard_key_commitment(portable_pk,portable_commitment.data(),32)==0);mca_secret_key_destroy(portable_sk);mca_public_key_destroy(portable_pk);
    wallet::pqportable::PrivateKeyMetadata key_meta{genesis,portable_commitment};auto key_record=wallet::pqportable::EncodePrivateKey(key_meta,master);std::array<uint8_t,160> sdk_key{};
    assert(mca_portable_export(m,2,genesis.data(),32,nullptr,0,sdk_key.data(),160,1)==0 && std::equal(key_record.begin(),key_record.end(),sdk_key.begin()));
    assert(wallet::pqportable::DecodePrivateKey(sdk_key,genesis).has_value());
    assert(mca_portable_import(2,genesis.data(),32,key_record.data(),key_record.size(),0,&recovered,recovered_meta.data(),12)==0);mca_master_seed_destroy(recovered);recovered=nullptr;
    for(size_t i=0;i<sdk_seed.size();++i){sdk_seed[i]^=1;assert(mca_portable_import(1,genesis.data(),32,sdk_seed.data(),sdk_seed.size(),0,&recovered,recovered_meta.data(),12)!=0 && !recovered);sdk_seed[i]^=1;}
    for(size_t i=0;i<sdk_key.size();++i){sdk_key[i]^=1;assert(mca_portable_import(2,genesis.data(),32,sdk_key.data(),sdk_key.size(),0,&recovered,recovered_meta.data(),12)!=0 && !recovered);sdk_key[i]^=1;}
    memory_cleanse(sdk_seed.data(),sdk_seed.size());memory_cleanse(sdk_key.data(),sdk_key.size());
    // Core's actual wallet record Serialize method and unmodified HMAC primitive.
    // MAC parity is not a claim of deterministic ownership of these public fixtures.
    size_t record_cases=0;
    for(uint8_t network_byte:{uint8_t{0},uint8_t{255}})for(size_t count:{0u,1u,253u,4096u}) {
        wallet::PQGroupRecords records;records.genesis.fill(network_byte);
        for(size_t i=0;i<count;++i){
            wallet::PQGroupRecord record;record.group=static_cast<uint32_t>(i/64);
            record.address=static_cast<uint32_t>(i%64);record.nonce[0]=static_cast<uint8_t>(i);
            record.nonce[1]=static_cast<uint8_t>(i>>8);records.issued.push_back(record);
        }
        auto metadata_bytes=mercaweave::SerializeBytes(records);metadata_bytes.resize(metadata_bytes.size()-48);
        constexpr std::string_view domain{"Mercatura/PQGroupCWalletRecords/v1"};
        std::array<uint8_t,48> actual_mac{},expected_mac{};
        CHMAC_SHA3_384(master.data(),master.size())
            .Write({reinterpret_cast<const uint8_t*>(domain.data()),domain.size()})
            .Write(metadata_bytes).Finalize(expected_mac);
        assert(mca_mercaweave_records_mac(m,records.genesis.data(),32,metadata_bytes.data(),metadata_bytes.size(),actual_mac.data(),48)==0);
        assert(actual_mac==expected_mac);++record_cases;
    }
    mca_master_seed_destroy(m);memory_cleanse(master.data(),master.size());
    std::printf("PASS: %zu unmodified Core Standard/MercaWeave key/derivation/cross-signature cases, nonce/commitment/hash/PQH384/HKDF parity\n",cases);
    std::printf("PASS: %zu Core group record serialization/HMAC parity cases\n",record_cases);
}
