// Port of selected pinned Go math algorithms. Source identities are recorded
// independently alongside this dormant provider; no import is enabled here.
// Copyright 2010 The Go Authors. All rights reserved.
// ====================================================
// Copyright (C) 1993 by Sun Microsystems, Inc. All rights reserved.
//
// Developed at SunPro, a Sun Microsystems, Inc. business.
// Permission to use, copy, modify, and distribute this
// software is freely granted, provided that this notice
// is preserved.
// ====================================================
/* Go source BSD notice:
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
*/

// Derived from pinned Go1.26.3 math/j0.go, j1.go and jn.go. Keep the
// pinned scalar grouping, including the stock tiny-input and signed-order
// choices, rather than routing Bessel operations to system libm.
use crate::go_native_log::log_amd64;

const GO_NAN: f64 = f64::from_bits(0x7ff8_0000_0000_0001);
const INV_SQRT_PI: f64 = f64::from_bits(0x3fe2_0dd7_5042_9b6d);
const TWO_OVER_PI: f64 = f64::from_bits(0x3fe4_5f30_6dc9_c883);
const TWO_M54: f64 = f64::from_bits(0x3c90_0000_0000_0000);
const TWO_M29: f64 = f64::from_bits(0x3e20_0000_0000_0000);
const TWO_M27: f64 = f64::from_bits(0x3e40_0000_0000_0000);
const TWO_M13: f64 = f64::from_bits(0x3f20_0000_0000_0000);
const TWO129: f64 = f64::from_bits(0x4800_0000_0000_0000);
const TWO302: f64 = f64::from_bits(0x52d0_0000_0000_0000);

const P0R8: [f64; 6] = [
    f64::from_bits(0x0000_0000_0000_0000),
    f64::from_bits(0xbfb1_ffff_ffff_fd32),
    f64::from_bits(0xc020_29d0_b44f_a779),
    f64::from_bits(0xc070_1102_7b19_e863),
    f64::from_bits(0xc0a3_6a6e_cd4d_cafc),
    f64::from_bits(0xc0b4_850b_36cc_643d),
];

const P0S8: [f64; 5] = [
    f64::from_bits(0x405d_2233_07a9_6751),
    f64::from_bits(0x40ad_f37d_5059_6938),
    f64::from_bits(0x40e3_d2bb_6eb6_b05f),
    f64::from_bits(0x40fc_810f_8f9f_a9bd),
    f64::from_bits(0x40e7_4177_4f2c_49dc),
];

const P0R5: [f64; 6] = [
    f64::from_bits(0xbda9_18b1_47e4_95cc),
    f64::from_bits(0xbfb1_ffff_e69a_fbc6),
    f64::from_bits(0xc010_a370_f90c_6bbf),
    f64::from_bits(0xc050_eb2f_5a7d_1783),
    f64::from_bits(0xc074_b3b3_6742_cc63),
    f64::from_bits(0xc075_a6ef_28a3_8bd7),
];

const P0S5: [f64; 5] = [
    f64::from_bits(0x404e_6081_0c98_c5de),
    f64::from_bits(0x4090_6d02_5c7e_2864),
    f64::from_bits(0x40b7_5af8_8fbe_1d60),
    f64::from_bits(0x40c2_ccb8_fa76_fa38),
    f64::from_bits(0x40a2_cc1d_c70b_e864),
];

const P0R3: [f64; 6] = [
    f64::from_bits(0xbe25_e103_6fe1_aa86),
    f64::from_bits(0xbfb1_fff6_f7c0_e24b),
    f64::from_bits(0xc003_45b2_aea4_8074),
    f64::from_bits(0xc035_f74a_4cb9_4e14),
    f64::from_bits(0xc04d_0a22_420a_1a45),
    f64::from_bits(0xc03f_72ac_a892_d80f),
];

const P0S3: [f64; 5] = [
    f64::from_bits(0x4041_ed92_8407_7dd3),
    f64::from_bits(0x4076_9839_464a_7c0e),
    f64::from_bits(0x4092_a66e_6d10_61d6),
    f64::from_bits(0x4091_9ffc_b8c3_9b7e),
    f64::from_bits(0x4065_b296_fc37_9081),
];

const P0R2: [f64; 6] = [
    f64::from_bits(0xbe77_d316_e927_026d),
    f64::from_bits(0xbfb1_ff62_495e_1e42),
    f64::from_bits(0xbff7_3639_8a24_a843),
    f64::from_bits(0xc01e_8af3_edaf_a7f3),
    f64::from_bits(0xc026_62e6_c524_6303),
    f64::from_bits(0xc009_de81_af8f_e70f),
];

const P0S2: [f64; 5] = [
    f64::from_bits(0x4036_3865_908b_5959),
    f64::from_bits(0x4061_069e_0ee8_878f),
    f64::from_bits(0x4070_e786_42ea_079b),
    f64::from_bits(0x4063_3c03_3ab6_faff),
    f64::from_bits(0x402d_50b3_4439_1809),
];

const Q0R8: [f64; 6] = [
    f64::from_bits(0x0000_0000_0000_0000),
    f64::from_bits(0x3fb2_bfff_ffff_fe2c),
    f64::from_bits(0x4027_8952_5bb3_34d6),
    f64::from_bits(0x4081_6d63_1530_1825),
    f64::from_bits(0x40c1_4d99_3e18_f46d),
    f64::from_bits(0x40e2_12d4_0e90_1566),
];

const Q0S8: [f64; 6] = [
    f64::from_bits(0x4064_78d5_365b_39bc),
    f64::from_bits(0x40bf_a258_4e6b_0563),
    f64::from_bits(0x4101_6652_54d3_8c3f),
    f64::from_bits(0x4128_83da_83a5_2b43),
    f64::from_bits(0x4129_a66b_28de_0b3d),
    f64::from_bits(0xc114_fd6d_2c95_30c5),
];

const Q0R5: [f64; 6] = [
    f64::from_bits(0x3db4_3d8f_29cc_8cd9),
    f64::from_bits(0x3fb2_bfff_d172_b04c),
    f64::from_bits(0x4017_57b0_b995_3dd3),
    f64::from_bits(0x4060_e392_0a87_88e9),
    f64::from_bits(0x4090_0cf9_9dc8_c481),
    f64::from_bits(0x409f_17e9_53c6_e3a6),
];

const Q0S5: [f64; 6] = [
    f64::from_bits(0x4054_b1b3_fb5e_1543),
    f64::from_bits(0x40a0_3ba0_da21_c0ce),
    f64::from_bits(0x40d2_67d2_7b59_1e6d),
    f64::from_bits(0x40eb_b5e3_97e0_2372),
    f64::from_bits(0x40e1_9118_1f7a_54a0),
    f64::from_bits(0xc0b4_ea57_bedb_c609),
];

const Q0R3: [f64; 6] = [
    f64::from_bits(0x3e32_cd03_6ade_cb82),
    f64::from_bits(0x3fb2_bfee_0e8d_0842),
    f64::from_bits(0x400a_c0fc_6114_9cf5),
    f64::from_bits(0x4045_4f98_962d_aedd),
    f64::from_bits(0x4065_59db_e25e_fd1f),
    f64::from_bits(0x4064_d77c_81fa_21e0),
];

const Q0S3: [f64; 6] = [
    f64::from_bits(0x4048_6122_bfe3_43a6),
    f64::from_bits(0x4086_2d83_8654_4eb3),
    f64::from_bits(0x40ac_f04b_e44d_fc63),
    f64::from_bits(0x40b9_3c6c_d7c7_6a28),
    f64::from_bits(0x40a3_a8aa_d94f_b1c0),
    f64::from_bits(0xc062_a7eb_201c_f40f),
];

const Q0R2: [f64; 6] = [
    f64::from_bits(0x3e84_313b_54f7_6bdb),
    f64::from_bits(0x3fb2_bec5_3e88_3e34),
    f64::from_bits(0x3fff_f897_e727_779c),
    f64::from_bits(0x402c_fdbf_aaf9_6fe5),
    f64::from_bits(0x403f_aa8e_29fb_dc4a),
    f64::from_bits(0x4030_40b1_7181_4bb4),
];

const Q0S2: [f64; 6] = [
    f64::from_bits(0x403e_5d96_f7c0_7aed),
    f64::from_bits(0x4070_d591_e4d1_4b40),
    f64::from_bits(0x408a_6645_22b3_bf22),
    f64::from_bits(0x408b_977c_9c5c_c214),
    f64::from_bits(0x406a_9553_0e00_1365),
    f64::from_bits(0xc015_3e6a_f8b3_2931),
];

const P1R8: [f64; 6] = [
    f64::from_bits(0x0000_0000_0000_0000),
    f64::from_bits(0x3fbd_ffff_ffff_fcce),
    f64::from_bits(0x402a_7a9d_357f_7fce),
    f64::from_bits(0x4079_c0d4_652e_a590),
    f64::from_bits(0x40ae_457d_a3a5_32cc),
    f64::from_bits(0x40be_ea7a_c327_82dd),
];

const P1S8: [f64; 5] = [
    f64::from_bits(0x405c_8d45_8e65_6cac),
    f64::from_bits(0x40ac_85dc_964d_274f),
    f64::from_bits(0x40e2_0b86_97c5_bb7f),
    f64::from_bits(0x40f7_d42c_b28f_17bb),
    f64::from_bits(0x40de_1511_697a_0b2d),
];

const P1R5: [f64; 6] = [
    f64::from_bits(0x3dad_0667_dae1_ca7d),
    f64::from_bits(0x3fbd_ffff_e2c1_0043),
    f64::from_bits(0x401b_3604_6e63_15e3),
    f64::from_bits(0x405b_13b9_4526_02ed),
    f64::from_bits(0x4080_2d16_d052_d649),
    f64::from_bits(0x4080_85b8_bb7e_0cb7),
];

const P1S5: [f64; 5] = [
    f64::from_bits(0x404d_a3ea_a8af_633d),
    f64::from_bits(0x408e_fb36_1b06_6701),
    f64::from_bits(0x40b4_e944_5706_b6fb),
    f64::from_bits(0x40be_a4b0_b8a5_bb15),
    f64::from_bits(0x4097_8030_036f_5e51),
];

const P1R3: [f64; 6] = [
    f64::from_bits(0x3e29_fc21_a7ad_9edd),
    f64::from_bits(0x3fbd_fff5_5b21_d17b),
    f64::from_bits(0x400f_76bc_e85e_ad8a),
    f64::from_bits(0x4041_8f48_9da6_d129),
    f64::from_bits(0x4056_c385_4d2c_1837),
    f64::from_bits(0x4048_478f_8ea8_3ee5),
];

const P1S3: [f64; 5] = [
    f64::from_bits(0x4041_6549_a134_069c),
    f64::from_bits(0x4075_0c33_07f1_a75f),
    f64::from_bits(0x4090_5b7c_5037_d523),
    f64::from_bits(0x408b_d67d_a32e_31e9),
    f64::from_bits(0x4059_f26d_7c2e_ed53),
];

const P1R2: [f64; 6] = [
    f64::from_bits(0x3e7c_e9d4_f655_44f4),
    f64::from_bits(0x3fbd_ff42_be76_0d83),
    f64::from_bits(0x4002_f2b7_f98f_aec0),
    f64::from_bits(0x4028_7c37_7f71_a964),
    f64::from_bits(0x4031_b1a8_177f_8ee2),
    f64::from_bits(0x4014_4b49_a574_c1fe),
];

const P1S2: [f64; 5] = [
    f64::from_bits(0x4035_6fbd_8ad5_ecdc),
    f64::from_bits(0x405f_5293_14f9_2cd5),
    f64::from_bits(0x406d_08d8_d5a2_dbd9),
    f64::from_bits(0x405d_6b7a_da18_84a9),
    f64::from_bits(0x4020_bab1_f44e_5192),
];

const Q1R8: [f64; 6] = [
    f64::from_bits(0x0000_0000_0000_0000),
    f64::from_bits(0xbfba_3fff_ffff_fdf3),
    f64::from_bits(0xc030_4591_a267_79f7),
    f64::from_bits(0xc087_bcd0_53e4_b576),
    f64::from_bits(0xc0c7_24e7_40f8_7415),
    f64::from_bits(0xc0e7_a6d0_65d0_9c6a),
];

const Q1S8: [f64; 6] = [
    f64::from_bits(0x4064_2ca6_de5b_cde5),
    f64::from_bits(0x40be_9162_d0d8_8419),
    f64::from_bits(0x4100_579a_b0b7_5e98),
    f64::from_bits(0x4125_f653_7286_9c19),
    f64::from_bits(0x4124_57d2_7719_ad5c),
    f64::from_bits(0xc111_f969_0ea5_aa18),
];

const Q1R5: [f64; 6] = [
    f64::from_bits(0xbdb6_fa43_1aa1_a098),
    f64::from_bits(0xbfba_3fff_cb59_7fef),
    f64::from_bits(0xc020_1ce6_ca03_ad4b),
    f64::from_bits(0xc066_f56d_6ca7_b9b0),
    f64::from_bits(0xc095_74c6_6931_734f),
    f64::from_bits(0xc0a4_68e3_88fd_a79d),
];

const Q1S5: [f64; 6] = [
    f64::from_bits(0x4054_51b2_ff5a_11b2),
    f64::from_bits(0x409f_1f31_e77b_f839),
    f64::from_bits(0x40d1_0f1f_0d64_ce29),
    f64::from_bits(0x40e8_576d_aaba_d197),
    f64::from_bits(0x40db_4b04_cf7c_364b),
    f64::from_bits(0xc0b2_6f2e_fcff_a004),
];

const Q1R3: [f64; 6] = [
    f64::from_bits(0xbe35_cfa9_d38f_c84f),
    f64::from_bits(0xbfba_3feb_51ae_ed54),
    f64::from_bits(0xc012_70c2_3302_d9ff),
    f64::from_bits(0xc04c_ec71_c25d_16da),
    f64::from_bits(0xc06c_87d3_4718_d55f),
    f64::from_bits(0xc06b_66b9_5f5c_1bf6),
];

const Q1S3: [f64; 6] = [
    f64::from_bits(0x4047_d523_ccd3_67e4),
    f64::from_bits(0x4085_0eeb_c031_ee3e),
    f64::from_bits(0x40aa_684e_448e_7c9a),
    f64::from_bits(0x40b5_abba_a61d_54a6),
    f64::from_bits(0x409d_bc7a_0dd4_df4b),
    f64::from_bits(0xc060_e670_290a_311f),
];

const Q1R2: [f64; 6] = [
    f64::from_bits(0xbe87_f126_44c6_26d2),
    f64::from_bits(0xbfba_3e8e_9148_b010),
    f64::from_bits(0xc006_0484_69bb_4eda),
    f64::from_bits(0xc033_a9e2_c168_907f),
    f64::from_bits(0xc045_29a3_de10_4aaa),
    f64::from_bits(0xc035_5f36_39cf_6e52),
];

const Q1S2: [f64; 6] = [
    f64::from_bits(0x403d_888a_78ae_64ff),
    f64::from_bits(0x406f_9f68_db82_1cba),
    f64::from_bits(0x4087_ac05_ce49_a0f7),
    f64::from_bits(0x4087_1b25_48d4_c029),
    f64::from_bits(0x4063_7e5e_3c3e_d8d4),
    f64::from_bits(0xc013_d686_e71b_e86b),
];

const J0_R: [f64; 4] = [
    f64::from_bits(0x3f8f_ffff_ffff_fffd),
    f64::from_bits(0xbf28_e6a5_b61a_c6e9),
    f64::from_bits(0x3ebe_b1d1_0c50_3919),
    f64::from_bits(0xbe33_d5e7_73d6_3fce),
];

const J0_S: [f64; 4] = [
    f64::from_bits(0x3f8f_fce8_82c8_c2a4),
    f64::from_bits(0x3f1e_a6d2_dd57_dbf4),
    f64::from_bits(0x3ea1_3b54_ce84_d5a9),
    f64::from_bits(0x3e14_08bc_f474_5d8f),
];

const Y0_U: [f64; 7] = [
    f64::from_bits(0xbfb2_e4d6_99cb_d01f),
    f64::from_bits(0x3fc6_9d01_9de9_e3fc),
    f64::from_bits(0xbf8c_4ce8_b16c_fa97),
    f64::from_bits(0x3f36_c54d_20b2_9b6b),
    f64::from_bits(0xbecf_fea7_73d2_5cad),
    f64::from_bits(0x3e55_0057_3b4e_abd4),
    f64::from_bits(0xbdc5_e43d_693f_b3c8),
];

const Y0_V: [f64; 4] = [
    f64::from_bits(0x3f8a_1270_91c9_c71a),
    f64::from_bits(0x3f13_ecbb_f578_c6c1),
    f64::from_bits(0x3e91_642d_7ff2_02fd),
    f64::from_bits(0x3dfe_5018_3bd6_d9ef),
];

const J1_R: [f64; 4] = [
    f64::from_bits(0xbfb0_0000_0000_0000),
    f64::from_bits(0x3f57_0d9f_9847_2c61),
    f64::from_bits(0xbef0_c5c6_ba16_9668),
    f64::from_bits(0x3e6a_aafa_46ca_0bd9),
];

const J1_S: [f64; 5] = [
    f64::from_bits(0x3f93_9d0b_1263_7e53),
    f64::from_bits(0x3f28_5f56_b9cd_f664),
    f64::from_bits(0x3eb3_bff8_333f_8498),
    f64::from_bits(0x3e35_ac88_c97d_ff2c),
    f64::from_bits(0x3dab_2acf_cfb9_7ed8),
];

const Y1_U: [f64; 5] = [
    f64::from_bits(0xbfc9_1866_143c_bc8a),
    f64::from_bits(0x3fa9_d3c7_7629_2cd1),
    f64::from_bits(0xbf5f_55e5_4844_f50f),
    f64::from_bits(0x3ef8_ab03_8fa6_b88e),
    f64::from_bits(0xbe78_ac00_5691_05b8),
];

const Y1_V: [f64; 5] = [
    f64::from_bits(0x3f94_650d_3f4d_a9f0),
    f64::from_bits(0x3f2a_8c89_6c25_7764),
    f64::from_bits(0x3eb6_c05a_894e_8ca6),
    f64::from_bits(0x3e3a_bf1d_5ba6_9a86),
    f64::from_bits(0x3db2_5039_daca_772a),
];

pub(crate) struct BesselTrigonometry {
    pub(crate) sincos: fn(f64) -> (f64, f64),
    pub(crate) cos: fn(f64) -> f64,
}

fn poly(a: &[f64], z: f64) -> f64 {
    let (&last, more) = a.split_last().expect("fixed nonempty coefficient series");
    more.iter().rev().fold(last, |running, coefficient| *coefficient + z * running)
}

fn asymptotic_coefficients(x: f64, one: bool) -> (f64, f64) {
    let kind = if x >= 8.0 { 0 } else if x >= 4.5454 { 1 } else if x >= 2.8571 { 2 } else { 3 };
    let (p, pd, q, qd) = if one {
        [(&P1R8, &P1S8, &Q1R8, &Q1S8), (&P1R5, &P1S5, &Q1R5, &Q1S5),
         (&P1R3, &P1S3, &Q1R3, &Q1S3), (&P1R2, &P1S2, &Q1R2, &Q1S2)][kind]
    } else {
        [(&P0R8, &P0S8, &Q0R8, &Q0S8), (&P0R5, &P0S5, &Q0R5, &Q0S5),
         (&P0R3, &P0S3, &Q0R3, &Q0S3), (&P0R2, &P0S2, &Q0R2, &Q0S2)][kind]
    };
    let z = 1.0 / (x * x);
    let p = 1.0 + poly(p, z) / (1.0 + z * poly(pd, z));
    let q0 = if one { 0.375 } else { -0.125 };
    let q = (q0 + poly(q, z) / (1.0 + z * poly(qd, z))) / x;
    (p, q)
}

fn big_x(x: f64, one: bool, second_kind: bool, trig: &BesselTrigonometry) -> f64 {
    let (s, c) = (trig.sincos)(x);
    let (mut sine, mut cosine) = if one { (-s - c, s - c) } else { (s - c, s + c) };
    if x < f64::MAX / 2.0 {
        let double_cos = (trig.cos)(x + x);
        let (repair_cosine, twice) = if one { (s * c > 0.0, double_cos) } else { (s * c < 0.0, -double_cos) };
        if repair_cosine {
            cosine = twice / sine;
        } else {
            sine = twice / cosine;
        }
    }
    let angle = if x > TWO129 {
        if second_kind { sine } else { cosine }
    } else {
        let (p, q) = asymptotic_coefficients(x, one);
        if second_kind { p * sine + q * cosine } else { p * cosine - q * sine }
    };
    INV_SQRT_PI * angle / x.sqrt()
}

pub(crate) fn j0(x: f64, trig: &BesselTrigonometry) -> f64 {
    if x.is_nan() {
        return x;
    }
    if x.is_infinite() {
        return 0.0;
    }
    if x == 0.0 {
        return 1.0;
    }
    let x = x.abs();
    if x >= 2.0 {
        return big_x(x, false, false, trig);
    }
    if x < TWO_M13 {
        return if x < TWO_M27 { 1.0 } else { 1.0 - (0.25 * x) * x };
    }
    let z = x * x;
    let r = z * poly(&J0_R, z);
    let s = 1.0 + z * poly(&J0_S, z);
    if x < 1.0 {
        return 1.0 + z * (-0.25 + r / s);
    }
    let u = 0.5 * x;
    (1.0 + u) * (1.0 - u) + z * (r / s)
}

pub(crate) fn y0(x: f64, trig: &BesselTrigonometry) -> f64 {
    if x < 0.0 || x.is_nan() {
        return GO_NAN;
    }
    if x == f64::INFINITY {
        return 0.0;
    }
    if x == 0.0 {
        return f64::NEG_INFINITY;
    }
    if x >= 2.0 {
        return big_x(x, false, true, trig);
    }
    if x <= TWO_M27 {
        return Y0_U[0] + TWO_OVER_PI * log_amd64(x);
    }
    let z = x * x;
    let u = poly(&Y0_U, z);
    let v = 1.0 + z * poly(&Y0_V, z);
    u / v + (TWO_OVER_PI * j0(x, trig)) * log_amd64(x)
}

pub(crate) fn j1(value: f64, trig: &BesselTrigonometry) -> f64 {
    if value.is_nan() {
        return value;
    }
    if value.is_infinite() || value == 0.0 {
        return 0.0;
    }
    let neg = value < 0.0;
    let x = value.abs();
    let result = if x >= 2.0 {
        big_x(x, true, false, trig)
    } else {
        if x < TWO_M27 {
            // The pinned early Go result uses the magnitude before the
            // ordinary sign correction. Do not substitute a different libm.
            return 0.5 * x;
        }
        let z = x * x;
        let r = (z * poly(&J1_R, z)) * x;
        let s = 1.0 + z * poly(&J1_S, z);
        0.5 * x + r / s
    };
    if neg { -result } else { result }
}

pub(crate) fn y1(x: f64, trig: &BesselTrigonometry) -> f64 {
    if x < 0.0 || x.is_nan() {
        return GO_NAN;
    }
    if x == f64::INFINITY {
        return 0.0;
    }
    if x == 0.0 {
        return f64::NEG_INFINITY;
    }
    if x >= 2.0 {
        return big_x(x, true, true, trig);
    }
    if x <= TWO_M54 {
        return -TWO_OVER_PI / x;
    }
    let z = x * x;
    let u = poly(&Y1_U, z);
    let v = 1.0 + z * poly(&Y1_V, z);
    x * (u / v) + TWO_OVER_PI * (j1(x, trig) * log_amd64(x) - 1.0 / x)
}

pub(crate) fn jn(mut n: i64, mut x: f64, trig: &BesselTrigonometry) -> f64 {
    if x.is_nan() {
        return x;
    }
    if x.is_infinite() {
        return 0.0;
    }
    if n == 0 {
        return j0(x, trig);
    }
    if x == 0.0 {
        return 0.0;
    }
    if n < 0 {
        n = n.wrapping_neg();
        x = -x;
    }
    if n == 1 {
        return j1(x, trig);
    }
    let neg = x < 0.0 && n & 1 != 0;
    let x = x.abs();
    let b = if (n as f64) <= x {
        if x >= TWO302 {
            let (s, c) = (trig.sincos)(x);
            let angle = match n & 3 {
                0 => c + s,
                1 => -c + s,
                2 => -c - s,
                _ => c - s,
            };
            INV_SQRT_PI * angle / x.sqrt()
        } else {
            let mut b = j1(x, trig);
            let mut a = j0(x, trig);
            let mut i = 1i64;
            while i < n {
                (a, b) = (b, b * (i.wrapping_add(i) as f64 / x) - a);
                i = i.wrapping_add(1);
            }
            b
        }
    } else if x < TWO_M29 {
        if n > 33 {
            0.0
        } else {
            let v = x * 0.5;
            let mut factorial = 1.0;
            let mut power = v;
            for i in 2..=n {
                factorial *= i as f64;
                power *= v;
            }
            power / factorial
        }
    } else {
        let w = n.wrapping_add(n) as f64 / x;
        let h = 2.0 / x;
        let mut q0 = w;
        let mut z = w + h;
        let mut q1 = w * z - 1.0;
        let mut k = 1i64;
        while q1 < 1.0e9 {
            k = k.wrapping_add(1);
            z += h;
            (q0, q1) = (q1, z * q1 - q0);
        }
        let m = n.wrapping_add(n);
        let mut t = 0.0;
        let mut i = n.wrapping_add(k).wrapping_mul(2);
        while i >= m {
            t = 1.0 / (i as f64 / x - t);
            i = i.wrapping_sub(2);
        }
        let mut a = t;
        let mut b = 1.0;
        let tmp = n as f64;
        let tmp = tmp * log_amd64(((2.0 / x) * tmp).abs());
        let scale = !(tmp < 7.097_827_128_933_84e2);
        let mut i = n.wrapping_sub(1);
        while i > 0 {
            let di = i.wrapping_add(i) as f64;
            (a, b) = (b, b * di / x - a);
            if scale && b > 1.0e100 {
                a /= b;
                t /= b;
                b = 1.0;
            }
            i = i.wrapping_sub(1);
        }
        t * j0(x, trig) / b
    };
    if neg { -b } else { b }
}

pub(crate) fn yn(mut n: i64, x: f64, trig: &BesselTrigonometry) -> f64 {
    if x < 0.0 || x.is_nan() {
        return GO_NAN;
    }
    if x == f64::INFINITY {
        return 0.0;
    }
    if n == 0 {
        return y0(x, trig);
    }
    if x == 0.0 {
        return if n < 0 && n & 1 != 0 { f64::INFINITY } else { f64::NEG_INFINITY };
    }

    let neg = n < 0 && n & 1 != 0;
    if n < 0 {
        n = n.wrapping_neg();
    }
    if n == 1 {
        let result = y1(x, trig);
        return if neg { -result } else { result };
    }
    let b = if x >= TWO302 {
        let (s, c) = (trig.sincos)(x);
        let angle = match n & 3 {
            0 => s - c,
            1 => -s - c,
            2 => -s + c,
            _ => s + c,
        };
        INV_SQRT_PI * angle / x.sqrt()
    } else {
        let mut a = y0(x, trig);
        let mut b = y1(x, trig);
        let mut i = 1i64;
        while i < n && b != f64::NEG_INFINITY {
            (a, b) = (b, (i.wrapping_add(i) as f64 / x) * b - a);
            i = i.wrapping_add(1);
        }
        b
    };
    if neg { -b } else { b }
}
