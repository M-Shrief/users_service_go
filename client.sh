#!/bin/bash
[ -n "$(go env GOBIN)" ] && export PATH="$(go env GOBIN):${PATH}"
[ -n "$(go env GOPATH)" ] && export PATH="$(go env GOPATH)/bin:${PATH}"

## Users' Singup
# buf curl \
#     --schema ./protobuf/users/v1/users.proto \
#     --protocol grpc \
#     --http2-prior-knowledge \
#     --data '{"username": "username10","password": "password","roles": ["Normal"]}'\
#     http://localhost:3001/users.v1.UsersService/Signup

## Users' Login
buf curl \
    --schema ./protobuf/users/v1/users.proto \
    --protocol grpc \
    --http2-prior-knowledge \
    --data '{"username": "username10","password": "password"}'\
    http://localhost:3001/users.v1.UsersService/Login

## Users' GetAll
# buf curl \
#     --schema ./protobuf/users/v1/users.proto \
#     --protocol grpc \
#     --http2-prior-knowledge \
#     --header "Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3ODcwMDM2MTgsImlhdCI6MTc4Njk5NjQxOCwicGVybWlzc2lvbnMiOlsiTm9ybWFsOnJlYWQiLCJOb3JtYWw6d3JpdGUiLCJEQkE6cmVhZCIsIkRCQTp3cml0ZSJdLCJ1c2VyIjp7ImlkIjoiYzNiM2IzNDctZDVmNi00YzUwLThjOTUtZTk4ZDcxZmUxZDJhIiwidXNlcm5hbWUiOiJ1c2VybmFtZTIiLCJyb2xlcyI6WyJOb3JtYWwiLCJEQkEiXX19.REyIFtMdSog3UEaYwvdsEz5nbYU72ofenxsz1BEQu7KSaznuggF4OyMjkh6c09jsrii0UhgQ5aQ1mT_6-8Wf0xF2mrATEQH8DlLtjKgpAhZ_Lkd8UrClPlMlBLh4qg4CSiwVqBlwpCGfAVsZ5i0vPO-5HNbnx69fhLuS2ITqk2iiWXZ60rtWMCjcG52DlqyHWABJFTRY4Hr4ICaZQUTnfCPFPjdUAbwxcr1oNXvnOu3NMEAqu3jxh-NuJwF53HaBqnEdYAzXh2TrbIVz_flxGfhCrg27kE3NKjU20q-ctNMgBSBHJjqVoRSaSNgQpFRskeMlxBgCSUH4XUX2Fdj382YKCWALGRY5ZHqmiM410mRo-Zs44IoBPjx_z2KfiQjrc3rv2YwkAe2g7FCE0hP6D_gUpTyNlmy4LUjEU6vviOGgt8eGUKi-728wdk_0I_8bZWZvh3pctC2JNNn_VbAmKOoK4czHt5-Kcw-2GFybF7bN9yg_mym6DxOFtvObl_JfN7kW_9wmaVxyi4Boca1qrhvn7fhlGoQY-kMqBqE9b1gxc0ItMW7exmt53A6utVNQ8fvkRbPFS6KdGL-sbGANZwP82KtLDUm_H75FZGwDeFEEUh852lMwCDxItgwmuDejF3E8990pX3iED2BdJP_SHZgW7bNeVRk-QU2V4m9t9Uk" \
#     --data '{"limit": 100, "offset": 0}' \
#     http://localhost:3001/users.v1.UsersService/GetAll


## Users' GetCurrentUser
# buf curl \
#     --schema ./protobuf/users/v1/users.proto \
#     --protocol grpc \
#     --http2-prior-knowledge \
#     --header "Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3ODcwMDM2MTgsImlhdCI6MTc4Njk5NjQxOCwicGVybWlzc2lvbnMiOlsiTm9ybWFsOnJlYWQiLCJOb3JtYWw6d3JpdGUiLCJEQkE6cmVhZCIsIkRCQTp3cml0ZSJdLCJ1c2VyIjp7ImlkIjoiYzNiM2IzNDctZDVmNi00YzUwLThjOTUtZTk4ZDcxZmUxZDJhIiwidXNlcm5hbWUiOiJ1c2VybmFtZTIiLCJyb2xlcyI6WyJOb3JtYWwiLCJEQkEiXX19.REyIFtMdSog3UEaYwvdsEz5nbYU72ofenxsz1BEQu7KSaznuggF4OyMjkh6c09jsrii0UhgQ5aQ1mT_6-8Wf0xF2mrATEQH8DlLtjKgpAhZ_Lkd8UrClPlMlBLh4qg4CSiwVqBlwpCGfAVsZ5i0vPO-5HNbnx69fhLuS2ITqk2iiWXZ60rtWMCjcG52DlqyHWABJFTRY4Hr4ICaZQUTnfCPFPjdUAbwxcr1oNXvnOu3NMEAqu3jxh-NuJwF53HaBqnEdYAzXh2TrbIVz_flxGfhCrg27kE3NKjU20q-ctNMgBSBHJjqVoRSaSNgQpFRskeMlxBgCSUH4XUX2Fdj382YKCWALGRY5ZHqmiM410mRo-Zs44IoBPjx_z2KfiQjrc3rv2YwkAe2g7FCE0hP6D_gUpTyNlmy4LUjEU6vviOGgt8eGUKi-728wdk_0I_8bZWZvh3pctC2JNNn_VbAmKOoK4czHt5-Kcw-2GFybF7bN9yg_mym6DxOFtvObl_JfN7kW_9wmaVxyi4Boca1qrhvn7fhlGoQY-kMqBqE9b1gxc0ItMW7exmt53A6utVNQ8fvkRbPFS6KdGL-sbGANZwP82KtLDUm_H75FZGwDeFEEUh852lMwCDxItgwmuDejF3E8990pX3iED2BdJP_SHZgW7bNeVRk-QU2V4m9t9Uk" \
#     http://localhost:3001/users.v1.UsersService/GetCurrentUser

## Users' GetUserById
# buf curl \
#     --schema ./protobuf/users/v1/users.proto \
#     --protocol grpc \
#     --http2-prior-knowledge \
#     --header "Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3ODcwMDU4NjcsImlhdCI6MTc4Njk5ODY2NywicGVybWlzc2lvbnMiOlsiTm9ybWFsOnJlYWQiLCJOb3JtYWw6d3JpdGUiXSwidXNlciI6eyJpZCI6IjcxMjQyZDBkLWQ4ZDQtNDE0MS1hYmQ1LWI0MDYyZTdiYmEzNiIsInVzZXJuYW1lIjoidXNlcm5hbWUxIiwicm9sZXMiOlsiTm9ybWFsIl19fQ.lXThv-wH7kqVgDwrPD1kWaAL4xbhp7WfeaAbVFUAvaz3HEtFm93ISPckDVx9CXVkqlOSsZChyL7YLH_m1XLHCd3xF30TOpTt0FzHenv-SakScOH3w9mb675MteamXyUTusoMddXH-YeywB_hxFCwaFCqtEG-RUFfRF2q2VcOGs39yqhoD12smQ23juQrnoUCOuZPk3HSHJ9RxNm9zZLcrvHf9oUbzMqIVe9KddJ4T88rEOzJNAopwfyJmyo2lDrrg9vIKvpqHOszu3kClaFLVkrINbF0gS12DFGp7o5ZdCRYpCV1Yu-1z-YBN7vKFc_FY_v4H0h8YbfPHdBceHiv9tK3ZxtXLJmMBYQptNBXpxN1KV2hyY3ofu2ToqGe3LDG86grlcTUXL5pE7nDesZhiEbz-xWTc8GCRiWkn1F-wXgMHMP_ZL1DXbDDkLdE95PAIlezs20NYCvYh4grnIQizAJRVolGdgnjLX0eY9e-hqlKgAQR6_Jd-vKtu1hZpAU0XeQxBn84FTYLMM0e-B1cf6SYmT2Mghxd755W0Ip62Q9fCKHgIpscmwFGm9vVkQA_9VUMTwKRGfnALmrARp_F7-5bh8WQJq7lEyJa_ON2iGoi5sHSC1ZYenGUEwFGCRv9xP_K2h1g2C7aJ1qeauVcBV8QVIFYyNToh7Er4aRRjIU" \
#     --data '{"id": "c3b3b347-d5f6-4c50-8c95-e98d71fe1d2a"}' \
#     http://localhost:3001/users.v1.UsersService/GetUserById

## Users' UpdateCurrentUser
# buf curl \
#     --schema ./protobuf/users/v1/users.proto \
#     --protocol grpc \
#     --http2-prior-knowledge \
#     --header "Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3ODcwNjA2NDcsImlhdCI6MTc4NzA1MzQ0NywicGVybWlzc2lvbnMiOlsiQmFubmVkOnJlYWQiLCJCYW5uZWQ6d3JpdGUiLCJOb3JtYWw6cmVhZCIsIk5vcm1hbDp3cml0ZSJdLCJ1c2VyIjp7ImlkIjoiNzEyNDJkMGQtZDhkNC00MTQxLWFiZDUtYjQwNjJlN2JiYTM2IiwidXNlcm5hbWUiOiJ1c2VybmFtZSoiLCJyb2xlcyI6WyJCYW5uZWQiLCJOb3JtYWwiXX19.cRBUcIvpK2Fjer9cZpp0MEBkQM_1Mf5yYp0TXojYYVBnyME9Vz7ZRsYoL5sb9cvg9Wa6H6WduKfF9zKVyOQl_3Z4Ky__6w0276r9BT8R8C1vcX6OL7WA8gkPCpceftkmP6ncLbEzpa8F2k3zaz_bpZeh8f6wvtyI-XjnQ8NqDaLxRwV-0u9Sdtbs0f4N2ACngKc_3q-ytEiEaBODYY7O-mjKulaGjI7_7ZvAlwDb6v5k4VauZIYT46bEk0vPOlnK6zurn970NWLcOWXpWg_b65_UYh2i4rRsCUPzX_rnLmT6fxepavFCdo6QX9KJbhONMTkBkSn3zVNIrCDM7F6BzVKHFr0B8q4gl0a89bG1sPdkiLDGOzXfrhYj_e6Sckf0gSkkyMPNu2JVniGMWbUEZWBTgTo0jJQIlOdMpd3wRyIqbn4kPpCZLt3pKM9TtWLjePCcLAoIfDgh4u3_Sf238jfQI4NDb83iq6Tf4vOUgdfYu_G4RkESHgJPY1-97gdK_cJTSEeuJm46nxV97sKl7ZP-w9iVGjAoH5F7WJD9ICZw9qWszb9hqIpgmeZKUu816ILZiCplI9brHGDc4OQuwMKyY8JQx3jXqMSqaxkS5MAGr8ntmNx0wRJK9JofwRJ7LdTQdSggxgWLgXoNGfAhIqhhGB0d1XSNHrmubc_AD20" \
#     --data '{"roles": ["Banned"]}' \
#     http://localhost:3001/users.v1.UsersService/UpdateCurrentUser

## Users' UpdateUserById
# buf curl \
#     --schema ./protobuf/users/v1/users.proto \
#     --protocol grpc \
#     --http2-prior-knowledge \
#     --header "Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3ODcwNjA5OTUsImlhdCI6MTc4NzA1Mzc5NSwicGVybWlzc2lvbnMiOlsiTm9ybWFsOnJlYWQiLCJOb3JtYWw6d3JpdGUiLCJEQkE6cmVhZCIsIkRCQTp3cml0ZSJdLCJ1c2VyIjp7ImlkIjoiYzNiM2IzNDctZDVmNi00YzUwLThjOTUtZTk4ZDcxZmUxZDJhIiwidXNlcm5hbWUiOiJ1c2VybmFtZTIiLCJyb2xlcyI6WyJOb3JtYWwiLCJEQkEiXX19.lNk9S_LmpsZ26aU2ko7hz_HugSPqUZwxdhkJ1S88hDio8hN7xUU3F9MZSn-I8YCRUBtLxSr-tmoB27Km7Wh_JYbEdK9M_r1i5_bWcL5YbiDYelQF5XogFIBvNA-pqDhAPbo1D4eHbg9DRLFv6n3opXjr_i7OabrttPk928S_P2LFK2JcBZtQtYlel9KWTiEIW6N4lOKa1wxeKoqUjBPGTzlq0AxvUTbstIOT2BQrEo32NZsVinCMYDyS3juQ_d01vtc4UAMZ13sPPdFqTSDJkpkvQCr6Iz9srEicM-jAEk2QgBcPp3pgJHnYHSlzK4mud1JUAEjqLEllDHT9urfzjhRicNGKjjbA--8XXWhWQw8UTAc57Y5XAMLG3y_TY7dxz6BRxIptABug-2QRqNJej380d5yHG9UE5RbWqRAOcaQzISNTR7NmSVoS_IpLuGn8iJCarHdx86V8Zd-DYi5t3piyl8abaePprGF2fFsWLx-wNkdJk2K_JlCDNdADLxbpbCldlVYuhGs9T6TnnqXfWt4K9_4qMjO0VEMYdyciYfVzQp3ppn10O0BLqdzIQxoPX5eY-G2I7UKMs_biZ19hWZ96D2ifFD3w17WZIzTykaPaLxFjQgAuY7cHoOPN4sSW6ROfY34103Qm6ly6KqmOpqwCsStjBlcUIZTlGDd1VAc" \
#     --data '{"id": "71242d0d-d8d4-4141-abd5-b4062e7bba36", "password": "password"}' \
#     http://localhost:3001/users.v1.UsersService/UpdateUserById

## Users' DeleteCurrentUser
# buf curl \
#     --schema ./protobuf/users/v1/users.proto \
#     --protocol grpc \
#     --http2-prior-knowledge \
#     --header "Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3ODcwNjE1MTcsImlhdCI6MTc4NzA1NDMxNywicGVybWlzc2lvbnMiOlsiTm9ybWFsOnJlYWQiLCJOb3JtYWw6d3JpdGUiXSwidXNlciI6eyJpZCI6IjcxMjQyZDBkLWQ4ZDQtNDE0MS1hYmQ1LWI0MDYyZTdiYmEzNiIsInVzZXJuYW1lIjoidXNlcm5hbWUxIiwicm9sZXMiOlsiTm9ybWFsIl19fQ.mmM6ECPB6-cgSZRl9wroMRw5vhpta46Zgr8tNGFMXC72YVwqB4bE_lakYomGa8rpHPU37Od-R6egT2paKnZ40WGwtQ5XsKWc8mYznmfZUTDE03ZoPMSKtO9wXaveAgmWS_2tWzyqngdZ7UiC_YI8HADcqL6XXDhoYENmTQfvfm-ko-spky6NtveSDuMBswZRY_4I3oG_MXCrHGsR2MQvZ9CRwXZwYBkROg1gYC0GEEWaPp_oGn3oeTUdp3d4dpJ_Fp6AfWyzWeVamKGNr4Ax2ZV4Ozb7xjtXyycdzQDlYfX_V8kIfqhLkiP7DHvmNNJOPwyvaTn8rDK4u-2FDwktegqOEJYx6Fd7ZqIFCEcePMUvUKsoSlEFDeFkKW7eV7CK8XYrWKrMC6IajT9uoNtKA7MDE5jgGrxCG530RTQ1bvxZJapuKwHtfEcm_YMUOK9nLAS3-bXhGHbhnbAdLIs_DeT3w5m8lKGlWkKySX1dAL8NN90h8u9sJY6AwzLCdV2CKGXLhAQSkrqO5Li8eVM-bURwl1A_T0VBcmD5AvVSqsje_eva7DBpmuMzFM1xW6MBzKB21Cju-XIvsks68F69m1CBQVd3URxQbJL7C0vaSCz1ouh96AdLG2EBcEhzm2gOoiPcF4kp9xe1aQxTRr4x293iY9dnpn0OVKIIQoU0FMo" \
#     http://localhost:3001/users.v1.UsersService/DeleteCurrentUser


## Users' DeleteUserById
# buf curl \
#     --schema ./protobuf/users/v1/users.proto \
#     --protocol grpc \
#     --http2-prior-knowledge \
#     --header "Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3ODcwNjE3ODYsImlhdCI6MTc4NzA1NDU4NiwicGVybWlzc2lvbnMiOlsiTm9ybWFsOnJlYWQiLCJOb3JtYWw6d3JpdGUiLCJEQkE6cmVhZCIsIkRCQTp3cml0ZSJdLCJ1c2VyIjp7ImlkIjoiYzNiM2IzNDctZDVmNi00YzUwLThjOTUtZTk4ZDcxZmUxZDJhIiwidXNlcm5hbWUiOiJ1c2VybmFtZTIiLCJyb2xlcyI6WyJOb3JtYWwiLCJEQkEiXX19.ATUtAkgym_4AAD1uVLGqAuSnbu2Qulvfm2zvimzA7lXAOCNBdIBoV4xBm_Q8AdYPqqxOVWx1qis8saHbW6tosCaOSn8xOhwRJ7LmYoqXkvqJlRle27idx36i-6dXHKeeDpwUfTcQNW1QGQq4rgEIQznbu1XTv9d54qU8pMlrHcuegnxEcccXzPtNSiBZfvUU7jS5k1qPhXQa5o7cAMcQyDDSjpEM-zrY4rPu158MsY-E_HrBUeekCDV9dCeVzynCEby-Kyh40ByARW0iepz938pfd_60C4lbK5ARt__5O9BZfcZ2EAwu_RClWukcyMcFTLtGuh0BptuaQEnkkGFsvd0uhdBdyRiOHkY1Q0aNnHUTBIrBMdeFVzFmVPGVS9BTAozS1P_zppzs7Y7DqZn4WcD88O2TIVuIPU4ugV3qAWZ9maOC9A4ICZBTM26tK2i5pGgio7v96SWVN3QBmYyTt65JLgbCAuwHG9I1flhGT2tnoGCIdaJC67qR0taY-4dlLI8btKOtzd6mqoAjsep-UbGMcTqMJcG-DOoP-ukEbBDwqwjhyUyYd0xNZcSc5zHw6k5Kf4HqtOMKwMkCy7nZRKg6RvPSbIAJMXG-D3H3DJzPyLk_jt537BL62mKTGeLfdu2TREsnacXl2HmGFKixjDH_JW6jE43MaWsKGA30NPg" \
#     --data '{"id": "1c850ebc-86fc-4349-9358-6969fd345ced"}' \
#     http://localhost:3001/users.v1.UsersService/DeleteUserById



## Users' BanUserById
# buf curl \
#     --schema ./protobuf/users/v1/users.proto \
#     --protocol grpc \
#     --http2-prior-knowledge \
#     --header "Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3ODcwNjI1NDUsImlhdCI6MTc4NzA1NTM0NSwicGVybWlzc2lvbnMiOlsiTm9ybWFsOnJlYWQiLCJOb3JtYWw6d3JpdGUiLCJEQkE6cmVhZCIsIkRCQTp3cml0ZSJdLCJ1c2VyIjp7ImlkIjoiYzNiM2IzNDctZDVmNi00YzUwLThjOTUtZTk4ZDcxZmUxZDJhIiwidXNlcm5hbWUiOiJ1c2VybmFtZTIiLCJyb2xlcyI6WyJOb3JtYWwiLCJEQkEiXX19.XJZO6Ho-y1CAYE8tkFKUeX2Mo_CXqf-XhR89w0OeOPm5SorCTEFXWUFVJaJQbestXcfM76N0S8QHL3hhrOvOhZdpWy5Zd0dPPQj1ngyAC8EIt0brJx4okqU8jtKW5iXHautHgkv-UNhmJLfZWEXt19KRSbSQ96y41Y8cJdWY9eAX9cAS05JKvwUxKx6YklI0-qIJQ_IGf-0A_h2lfGiU4lgtwndVND7EQjru5I9hFPrWSdeTcdrrgQ3IQgnwUmB5ejVea2U7EGzdOuEvfsrDf6aCFItO9QM-SDIUEf8LAUWF249MLeRfBAfhYcrY0qY6VYANI4a17MaPm8f20m5CRkyvx98H60NWI7fk5X8JHZ1RQ6B9oGq_-PoF_IzToW9LhEZygP9hNmk4xVKTIM1Y6IQpfJEVb5QZzeZoSeCU8XOGPZg-qNTm3YtCCONw7oQwyJTcK4jT58GAmQ0m8GKNl7ISUTb-v--2uhCXJFuRaBAqQT_pkEM45x_-mCtQDlMoTkCp2mdoKq2zTX7e-zpcCLuJh_YecNJL1O70vIEUPzUDEZHWao8k7LQUALuDb_b-d0wiev1JKOP62a-b87PhFUVwAkTf-S_7QxPPQc0jhZYu7CvGumc6eYwJtV5RdAmSJaKcQ1YbH8LBtt3sq_FOVsOWUu1jg6_1tjhJfyrf-vA" \
#     --data '{"id": "712fdb64-e7fd-442b-a0dd-846328aa93a2"}' \
#     http://localhost:3001/users.v1.UsersService/BanUserById
