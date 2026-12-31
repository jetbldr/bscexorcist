package bscexorcist

import (
	"math/big"
	"strings"
	"testing"

	"github.com/48Club/bscexorcist/protocols"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestDetectSandwichForBundle(t *testing.T) {
	tests := []struct {
		name    string
		logs    [][]*types.Log
		wantErr bool
	}{
		{
			name:    "testCase1",
			logs:    testCase1,
			wantErr: true,
		},
		{
			name:    "testCase2",
			logs:    testCase2,
			wantErr: true,
		},
		{
			name:    "testCase3",
			logs:    testCase3,
			wantErr: true,
		},
		{
			name:    "testCase4",
			logs:    testCase4,
			wantErr: true,
		},
		{
			name:    "testCase5",
			logs:    testCase5,
			wantErr: true,
		},
		{
			name:    "testCase6DODO",
			logs:    testCase6DODO,
			wantErr: true,
		},
		{
			name:    "testCase0",
			logs:    testCase0,
			wantErr: true,
		},
		{
			name:    "testCase7PancakeV4",
			logs:    testCase7PancakeV4,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := DetectSandwichForBundle(tt.logs); (err != nil) != tt.wantErr {
				t.Errorf("DetectSandwichForBundle() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

var (
	testCase0 = [][]*types.Log{
		// tx1
		{
			{
				Address: common.HexToAddress("0x5F4D3c0538cAf488053AaE0341f5A4A207F7Ff8e"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0x0000000000000000000000002104ba06a100d8cb1a3985237842d5647c157ab8"),
					common.HexToHash("0x0000000000000000000000002104ba06a100d8cb1a3985237842d5647c157ab8"),
				},
				Data: hexutil.MustDecode("0x0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001a38ea878535194ec0000000000000000000000000000000000000000000000aad7ffa9942a5d1c880000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		// tx2
		{
			{
				Address: common.HexToAddress("0x5F4D3c0538cAf488053AaE0341f5A4A207F7Ff8e"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0x000000000000000000000000d9c500dff816a1da21a48a732d3498bf09dc9aeb"),
					common.HexToHash("0x000000000000000000000000c7e53484f23333b722d47cc58e93f86806db6220"),
				},
				Data: hexutil.MustDecode("0x000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000003d1e994fc5cfcdff3e00000000000000000000000000000000000000000000152d02c7e14af68000190000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		// tx3
		{
			{
				Address: common.HexToAddress("0x5F4D3c0538cAf488053AaE0341f5A4A207F7Ff8e"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0x0000000000000000000000002104ba06a100d8cb1a3985237842d5647c157ab8"),
					common.HexToHash("0x0000000000000000000000002104ba06a100d8cb1a3985237842d5647c157ab8"),
				},
				Data: hexutil.MustDecode("0x0000000000000000000000000000000000000000000000aad7ffa9942a5d1c870000000000000000000000000000000000000000000000aad7ffa9942a5d1c8800000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000aca5d502e51879a5bd"),
			},
		},
	}

	testCase1 = [][]*types.Log{
		// tx1
		{
			{
				Address: common.HexToAddress("0xE21d99B42ECCbb7eA0e185f561B0a80fE1FC4d1C"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
				},
				Data: hexutil.MustDecode("0x00000000000000000000000000000000000000000000001a2241a49c6b6245af000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000010d978570f31444e0ce7"),
			},
		},
		// tx2
		{
			{
				Address: common.HexToAddress("0xE21d99B42ECCbb7eA0e185f561B0a80fE1FC4d1C"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
				},
				Data: hexutil.MustDecode("0x00000000000000000000000000000000000000000000000acf3b1b8894e40000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006dedd5cc45eb0799505"),
			},
		},
		// tx3
		{
			{
				Address: common.HexToAddress("0xE21d99B42ECCbb7eA0e185f561B0a80fE1FC4d1C"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
				},
				Data: hexutil.MustDecode("0x000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000058f71f3c5037542b775000000000000000000000000000000000000000000000008b621b4b388f9b2590000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		// tx4
		{
			{
				Address: common.HexToAddress("0xE21d99B42ECCbb7eA0e185f561B0a80fE1FC4d1C"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
				},
				Data: hexutil.MustDecode("0x0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000b4a06634a2dcf0b5572000000000000000000000000000000000000000000000011823e3b2b071b29270000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
	}

	testCase2 = [][]*types.Log{
		// tx1
		{
			{
				Address: common.HexToAddress("0x8BC4BE4d483d1B3EA5Bf7D5a392A3b4bD9A874A9"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
				},
				Data: hexutil.MustDecode("0x0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000b8807aba155303280000000000000000000000000000000000000000002b58249b01a661c0bcd08c0000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		// tx2
		{
			{
				Address: common.HexToAddress("0x8BC4BE4d483d1B3EA5Bf7D5a392A3b4bD9A874A9"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
				},
				Data: hexutil.MustDecode("0x00000000000000000000000000000000000000000002fca1f25b3dba8d6764410000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000011f852d27d9ffa52"),
			},
		},
		// tx3
		{
			{
				Address: common.HexToAddress("0x8BC4BE4d483d1B3EA5Bf7D5a392A3b4bD9A874A9"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
				},
				Data: hexutil.MustDecode("0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006de97e09bd1800000000000000000000000000000000000000000000000fb17f35d5ccd60f325f5e0000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		// tx4
		{
			{
				Address: common.HexToAddress("0x8BC4BE4d483d1B3EA5Bf7D5a392A3b4bD9A874A9"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
				},
				Data: hexutil.MustDecode("0x0000000000000000000000000000000000000000001156750acd75c0b37eb9d10000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000076d82e76d8bdbca2"),
			},
		},
		// tx5
		{
			{
				Address: common.HexToAddress("0x8BC4BE4d483d1B3EA5Bf7D5a392A3b4bD9A874A9"),
				Topics: []common.Hash{
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
					common.HexToHash("0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"),
				},
				Data: hexutil.MustDecode("0x0000000000000000000000000000000000000000001a01af903430a10d3e16ba0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000073f8036b326e0c03"),
			},
		},
	}

	testCase3 = [][]*types.Log{
		// tx1
		{
			{
				Address: common.HexToAddress("0x9Ae10A97634Ff4Cff2397D35DDD7f62C2446667D"),
				Topics: []common.Hash{
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
				},
				Data: hexutil.MustDecode("0xfffffffffffffffffffffffffffffffffffffffffffff32c5190561236a289a00000000000000000000000000000000000000000000000000d133dbb20f49e85000000000000000000000000000000000000000001031a64b244a9110948bbe0000000000000000000000000000000000000000000000a10991d832477b35a73fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe4fb3000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001c4709ca0c20"),
			},
		},
		// tx2
		{
			{
				Address: common.HexToAddress("0x9Ae10A97634Ff4Cff2397D35DDD7f62C2446667D"),
				Topics: []common.Hash{
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
				},
				Data: hexutil.MustDecode("0xfffffffffffffffffffffffffffffffffffffffffffffec80c99f25d775f4984000000000000000000000000000000000000000000000000013fbe85edc90000000000000000000000000000000000000000000001033a289b1564a5e06e79f1000000000000000000000000000000000000000000000a10991d832477b35a73fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe4fbd0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000002b381cb8400"),
			},
		},
		// tx3
		{
			{
				Address: common.HexToAddress("0x9Ae10A97634Ff4Cff2397D35DDD7f62C2446667D"),
				Topics: []common.Hash{
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
				},
				Data: hexutil.MustDecode("0x0000000000000000000000000000000000000000000007b2357632c1df3813d2fffffffffffffffffffffffffffffffffffffffffffffffff82218dadfb22c48000000000000000000000000000000000000000001027210cec6e24142da238c000000000000000000000000000000000000000000000a10991d832477b35a73fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe4f8100000000000000000000000000000000000000000000000010a4f26ee3c5117f0000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		// tx4
		{
			{
				Address: common.HexToAddress("0x9Ae10A97634Ff4Cff2397D35DDD7f62C2446667D"),
				Topics: []common.Hash{
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
				},
				Data: hexutil.MustDecode("0x00000000000000000000000000000000000000000000052178f9772bea25628bfffffffffffffffffffffffffffffffffffffffffffffffffac821a82c62031a00000000000000000000000000000000000000000101ed56dfbb168c2a220ce7000000000000000000000000000000000000000000000a10991d832477b35a73fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe4f580000000000000000000000000000000000000000000000000b18a19f428360ff0000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
	}

	testCase4 = [][]*types.Log{
		// tx1
		{
			{
				Address: common.HexToAddress("0xb6Bb744FB59fa399D09f67Ae3634942F533B577f"),
				Topics: []common.Hash{
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x00000000000000000000000000000000c5d17f1bb0245b5eb1cf27c28115996e"),
					common.HexToHash("0x00000000000000000000000000000000c5d17f1bb0245b5eb1cf27c28115996e"),
				},
				Data: hexutil.MustDecode("0xffffffffffffffffffffffffffffffffffffffffffffffff260af37100191b240000000000000000000000000000000000000000000000024b272c4a030060000000000000000000000000000000000000000001a4f8d670605487c25e5848ae0000000000000000000000000000000000000000000001127b950b545353219f00000000000000000000000000000000000000000000000000000000000026dc0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000180cbee2ac519"),
			},
		},
		// tx2
		{
			{
				Address: common.HexToAddress("0xb6Bb744FB59fa399D09f67Ae3634942F533B577f"),
				Topics: []common.Hash{
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x0000000000000000000000000f4a1d7fdf4890be35e71f3e0bbc4a0ec377eca3"),
					common.HexToHash("0x0000000000000000000000000f4a1d7fdf4890be35e71f3e0bbc4a0ec377eca3"),
				},
				Data: hexutil.MustDecode("0xffffffffffffffffffffffffffffffffffffffffffffffffe34853336dfc15ef0000000000000000000000000000000000000000000000004db73254763000000000000000000000000000000000000000000001a541501ac1e373df9a4cab350000000000000000000000000000000000000000000001127b950b545353219f00000000000000000000000000000000000000000000000000000000000026e90000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000032ee841b8000"),
			},
		},
		// tx3
		{
			{
				Address: common.HexToAddress("0xb6Bb744FB59fa399D09f67Ae3634942F533B577f"),
				Topics: []common.Hash{
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x00000000000000000000000000000000c5d17f1bb0245b5eb1cf27c28115996e"),
					common.HexToHash("0x00000000000000000000000000000000c5d17f1bb0245b5eb1cf27c28115996e"),
				},
				Data: hexutil.MustDecode("0x000000000000000000000000000000000000000000000000d9f50c8effe6e4dcfffffffffffffffffffffffffffffffffffffffffffffffdb4734e6942e114920000000000000000000000000000000000000001a3c40f235663b5146d9e256c00000000000000000000000000000000000000000000033610b8541f16501c5e00000000000000000000000000000000000000000000000000000000000026a200000000000000000000000000000000000000000000000000008ed7277121990000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
	}

	testCase5 = [][]*types.Log{
		// tx1
		{
			{
				Address: common.HexToAddress("0xcF59B8C8BAA2dea520e3D549F97d4e49aDE17057"),
				Topics: []common.Hash{
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x000000000000000000000000b5cb0555c0c51e603ead62c6437da65372e4e1b0"),
					common.HexToHash("0x000000000000000000000000b5cb0555c0c51e603ead62c6437da65372e4e1b0"),
				},
				Data: hexutil.MustDecode("0x00000000000000000000000000000000000000000000457023c6a77de0f332d2ffffffffffffffffffffffffffffffffffffffffffffffc9e4ee9e3f80a2abde0000000000000000000000000000000000000000001f3d7fa22fbeaa5c1d89e2000000000000000000000000000000000000000000000006e27bd7319038a46bfffffffffffffffffffffffffffffffffffffffffffffffffffffffffffdaa6b000000000000000000000000000000000000000000000000962c3e7ee2365c120000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		// tx2
		{
			{
				Address: common.HexToAddress("0x28e2Ea090877bF75740558f6BFB36A5ffeE9e9dF"),
				Topics: []common.Hash{
					common.HexToHash("0x40e9cecb9f5f1f1c5b9c97dec2917b7ee92e57ba5563708daca94dd84ad7112f"),
					common.HexToHash("0xc012e144f83cd4c616704b5391205ad0dc19719ca9f89b739a67a9b1d5316f17"),
					common.HexToHash("0x000000000000000000000000c0fab674ff7ddf8b891495ba9975b0fe1dcac735"),
				},
				Data: hexutil.MustDecode("0xffffffffffffffffffffffffffffffffffffffffffffe76eefee5f2095db0800000000000000000000000000000000000000000000000063030b852e1e7ba6300000000000000000000000000000000000000000201e4fb7bb2dc5c7940e7e13000000000000000000000000000000000000000000392bbff455b2bb9dafab33ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff5dd2000000000000000000000000000000000000000000000000000000000000000a"),
			}, {
				Address: common.HexToAddress("0xcF59B8C8BAA2dea520e3D549F97d4e49aDE17057"),
				Topics: []common.Hash{
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x0000000000000000000000007a7ad9aa93cd0a2d0255326e5fb145cec14997ff"),
					common.HexToHash("0x000000000000000000000000927c4306a908362694eece7e4f45c1624dd51721"),
				},
				Data: hexutil.MustDecode("0x000000000000000000000000000000000000000000000a0235f4380f2b3e7800ffffffffffffffffffffffffffffffffffffffffffffffffffdf98888f57ad3a0000000000000000000000000000000000000000001a8895ed39cbb97d40ba1b000000000000000000000000000000000000000000000006e27bd7319038a46bfffffffffffffffffffffffffffffffffffffffffffffffffffffffffffd9da900000000000000000000000000000000000000000000000015a543308721dedd0000000000000000000000000000000000000000000000000000000000000000"),
			}, {
				Address: common.HexToAddress("0x81C7294b66955824BC04acB642ae8dC58e6cE507"),
				Topics: []common.Hash{
					common.HexToHash("0xc42079f94a6350d7e6235f29174924f928cc2ac818eb64fed8004e115fbcca67"),
					common.HexToHash("0x0000000000000000000000007a7ad9aa93cd0a2d0255326e5fb145cec14997ff"),
					common.HexToHash("0x000000000000000000000000927c4306a908362694eece7e4f45c1624dd51721"),
				},
				Data: hexutil.MustDecode("0x0000000000000000000000000000000000000000000009194852618227501000ffffffffffffffffffffffffffffffffffffffffffffffdb7dc39bf9b68a3d1400000000000000000000000000000000000000001ec15609a9c3c315b47cc4390000000000000000000000000000000000000000000002181e7c4540269d76a3ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff5a6f"),
			}, {
				Address: common.HexToAddress("0x28e2Ea090877bF75740558f6BFB36A5ffeE9e9dF"),
				Topics: []common.Hash{
					common.HexToHash("0x40e9cecb9f5f1f1c5b9c97dec2917b7ee92e57ba5563708daca94dd84ad7112f"),
					common.HexToHash("0xb2008c0126f1adeed67d42da44ac4b5c5abd9ef156bd93c106e082cb10e04552"),
					common.HexToHash("0x000000000000000000000000c0fab674ff7ddf8b891495ba9975b0fe1dcac735"),
				},
				Data: hexutil.MustDecode("0xffffffffffffffffffffffffffffffffffffffffffffff712f87ca2fadd49f5f0000000000000000000000000000000000000000000000023f8adb35e075df3900000000000000000000000000000000000000000000000000000001000276a40000000000000000000000000000000000000000000000000000000000000000fffffffffffffffffffffffffffffffffffffffffffffffffffffffffff276180000000000000000000000000000000000000000000000000000000000000008"),
			}, {
				Address: common.HexToAddress("0x28e2Ea090877bF75740558f6BFB36A5ffeE9e9dF"),
				Topics: []common.Hash{
					common.HexToHash("0x40e9cecb9f5f1f1c5b9c97dec2917b7ee92e57ba5563708daca94dd84ad7112f"),
					common.HexToHash("0xed461e6026d36fa5c289a288cc450fb7556ad2e2642fcda0d173a284140d96bd"),
					common.HexToHash("0x000000000000000000000000c0fab674ff7ddf8b891495ba9975b0fe1dcac735"),
				},
				Data: hexutil.MustDecode("0xffffffffffffffffffffffffffffffffffffffffffffff17125e2972fc1198000000000000000000000000000000000000000000000000005a740cfe34ef868d000000000000000000000000000000000000000000006c756dcfcc1d9835b57e00000000000000000000000000000000000000000000000000592f0d2b1cd66dfffffffffffffffffffffffffffffffffffffffffffffffffffffffffffc5a6c0000000000000000000000000000000000000000000000000000000000000005"),
			},
		},
		// tx3
		{
			{
				Address: common.HexToAddress("0xcF59B8C8BAA2dea520e3D549F97d4e49aDE17057"),
				Topics: []common.Hash{
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x000000000000000000000000695a122b5e936f82719217c4823025bff07b4d51"),
					common.HexToHash("0x000000000000000000000000695a122b5e936f82719217c4823025bff07b4d51"),
				},
				Data: hexutil.MustDecode("0xffffffffffffffffffffffffffffffffffffffffffffb746104a3e2f947dfe4900000000000000000000000000000000000000000000001b0d88b0e03faeaa110000000000000000000000000000000000000000201f03bbdfb9eeaa39b2be67000000000000000000000000000000000000000000169e8c5e068dbeecfd0694ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff5dd40000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000003a81c4e7fdc86c"),
			},
		},
		// tx4
		{
			{
				Address: common.HexToAddress("0xcF59B8C8BAA2dea520e3D549F97d4e49aDE17057"),
				Topics: []common.Hash{
					common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"),
					common.HexToHash("0x000000000000000000000000695a122b5e936f82719217c4823025bff07b4d51"),
					common.HexToHash("0x000000000000000000000000695a122b5e936f82719217c4823025bff07b4d51"),
				},
				Data: hexutil.MustDecode("0xfffffffffffffffffffffffffffffffffffffffffffff949fea54034d018f33900000000000000000000000000000000000000000000001b0d88b0e03faeaa110000000000000000000000000000000000000000201fb01f52e928503fcc55ce0000000000000000000000000000000000000000004dd7131578ce1d99162e57ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff5dd60000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000003a81c4e7fdc914"),
			},
		},
	}

	// PancakeSwap V4 sandwich attack test case
	// From online.logs - 3 swaps on the same pool with sandwich pattern
	// Front run: amount0 negative (token0 out), amount1 positive (token1 in) -> token1 to token0 (IsToken0To1 = false)
	// Trigger: same direction as front run
	// Back run: amount0 positive (token0 in), amount1 negative (token1 out) -> token0 to token1 (IsToken0To1 = true)
	testCase7PancakeV4 = [][]*types.Log{
		// tx1 - Front run
		{
			{
				Address: common.HexToAddress("0xa0ffb9c1ce1fe56963b0321b32e7a030211405bb"),
				Topics: []common.Hash{
					common.HexToHash("0x04206ad2b7c0f463bff3dd4f33c5735b0f2957a351e4f79763a4fa9e775dd237"),
					common.HexToHash("0x9a5d9822856a5b78491108a85725d4488352ccd5dcff2f8dbcd0a5a4b5edb3be"),
					common.HexToHash("0x00000000000000000000000048D9cb0C40287A377e961925BD89F777FfDc4eed"),
				},
				Data: hexutil.MustDecode("0xfffffffffffffffffffffffffffffffffffffffffffffff4cc8e67ac48193c2900000000000000000000000000000000000000000000015cddb347054b809f3b00000000000000000000000000000000000000058bd524e66275ce25175b6c74000000000000000000000000000000000000000000001372e02bfd18e3d45a3200000000000000000000000000000000000000000000000000000000000085d800000000000000000000000000000000000000000000000000000000000000630000000000000000000000000000000000000000000000000000000000000020"),
			},
		},
		// tx2 - Trigger (victim)
		{
			{
				Address: common.HexToAddress("0xa0ffb9c1ce1fe56963b0321b32e7a030211405bb"),
				Topics: []common.Hash{
					common.HexToHash("0x04206ad2b7c0f463bff3dd4f33c5735b0f2957a351e4f79763a4fa9e775dd237"),
					common.HexToHash("0x9a5d9822856a5b78491108a85725d4488352ccd5dcff2f8dbcd0a5a4b5edb3be"),
					common.HexToHash("0x000000000000000000000000000000000000000000000000000000000000dead"), // PancakeSwapInfinityHookAdapter placeholder
				},
				Data: hexutil.MustDecode("0xffffffffffffffffffffffffffffffffffffffffffffffef4b1c01c1c845e1b90000000000000000000000000000000000000000000001f87765aaa21c6b2110000000000000000000000000000000000000000571e4f2c1e243270f9bea3862000000000000000000000000000000000000000000001372e02bfd18e3d45a32000000000000000000000000000000000000000000000000000000000000846700000000000000000000000000000000000000000000000000000000000000630000000000000000000000000000000000000000000000000000000000000020"),
			},
		},
		// tx3 - Back run
		{
			{
				Address: common.HexToAddress("0xa0ffb9c1ce1fe56963b0321b32e7a030211405bb"),
				Topics: []common.Hash{
					common.HexToHash("0x04206ad2b7c0f463bff3dd4f33c5735b0f2957a351e4f79763a4fa9e775dd237"),
					common.HexToHash("0x9a5d9822856a5b78491108a85725d4488352ccd5dcff2f8dbcd0a5a4b5edb3be"),
					common.HexToHash("0x00000000000000000000000048D9cb0C40287A377e961925BD89F777FfDc4eed"),
				},
				Data: hexutil.MustDecode("0x00000000000000000000000000000000000000000000000b9de0e60d11af2732fffffffffffffffffffffffffffffffffffffffffffffea3224cb8fab47f60c6000000000000000000000000000000000000000583d48d17745ab37c7ce460ee000000000000000000000000000000000000000000001372e02bfd18e3d45a32000000000000000000000000000000000000000000000000000000000000856700000000000000000000000000000000000000000000000000000000000000630000000000000000000000000000000000000000000000000000000000000020"),
			},
		},
	}

	testCase6DODO = [][]*types.Log{
		// tx1
		{
			{
				Address: common.HexToAddress("0x47423Dbe87f337A4a5c17Cc57d09B971d501DD14"),
				Topics: []common.Hash{
					common.HexToHash("0xc2c0245e056d5fb095f04cd6373bc770802ebd1e6c918eb78fdef843cdb37b0f"),
				},
				Data: hexutil.MustDecode("0x0000000000000000000000008ac76a51cc950d9822d68b83fe1ad97b32cd580d00000000000000000000000055d398326f99059ff775485246999027b31979550000000000000000000000000000000000000000000005884678fede0dd416b10000000000000000000000000000000000000000000005875c290aca3bfc4a7f00000000000000000000000042a7898c2cbfd351603551ff626c6493e4fef75100000000000000000000000042a7898c2cbfd351603551ff626c6493e4fef751"),
			},
		},
		// tx2
		{
			{
				Address: common.HexToAddress("0x47423Dbe87f337A4a5c17Cc57d09B971d501DD14"),
				Topics: []common.Hash{
					common.HexToHash("0xc2c0245e056d5fb095f04cd6373bc770802ebd1e6c918eb78fdef843cdb37b0f"),
				},
				Data: hexutil.MustDecode("0x0000000000000000000000008ac76a51cc950d9822d68b83fe1ad97b32cd580d00000000000000000000000055d398326f99059ff775485246999027b31979550000000000000000000000000000000000000000000001e239086fb266dbd0000000000000000000000000000000000000000000000001dfc3e5c4d000738b970000000000000000000000004a99693dbc7545efc4b39431f163adcb4ed541fb0000000000000000000000004a99693dbc7545efc4b39431f163adcb4ed541fb"),
			},
		},
		// tx3
		{
			{
				Address: common.HexToAddress("0x47423Dbe87f337A4a5c17Cc57d09B971d501DD14"),
				Topics: []common.Hash{
					common.HexToHash("0xc2c0245e056d5fb095f04cd6373bc770802ebd1e6c918eb78fdef843cdb37b0f"),
				},
				Data: hexutil.MustDecode("0x00000000000000000000000055d398326f99059ff775485246999027b31979550000000000000000000000008ac76a51cc950d9822d68b83fe1ad97b32cd580d0000000000000000000000000000000000000000000005875c290aca3bfc4a7f00000000000000000000000000000000000000000000058a746dece7b6fba04a000000000000000000000000946d7590da72429897a765972ad7922e7040483d000000000000000000000000946d7590da72429897a765972ad7922e7040483d"),
			},
		},
	}
)

// --- Regression: a single multi-hop transaction must not fabricate a sandwich ---
//
// PancakeV3 swap signature; reused to build synthetic V3 swap logs.
const v3SwapSig = "0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83"

// int256Bytes encodes a signed int into a 32-byte big-endian two's-complement word,
// matching tools.DecodeSignedInt256.
func int256Bytes(v int64) []byte {
	b := big.NewInt(v)
	if v < 0 {
		b.Add(new(big.Int).Lsh(big.NewInt(1), 256), b)
	}
	out := make([]byte, 32)
	b.FillBytes(out)
	return out
}

// v3SwapLog builds a valid PancakeV3 Swap log (3 topics, 224-byte data).
// Pool-perspective: amount0>0/amount1<0 => token0->token1 (IsToken0To1==true);
// amount0<0/amount1>0 => token1->token0 (IsToken0To1==false).
func v3SwapLog(pool common.Address, amount0, amount1 int64) *types.Log {
	data := make([]byte, 224) // amount0, amount1, sqrtPriceX96, liquidity, tick, protocolFeesToken0, protocolFeesToken1
	copy(data[0:32], int256Bytes(amount0))
	copy(data[32:64], int256Bytes(amount1))
	return &types.Log{
		Address: pool,
		Topics: []common.Hash{
			common.HexToHash(v3SwapSig),
			common.HexToHash("0x0000000000000000000000001111111111111111111111111111111111111111"),
			common.HexToHash("0x0000000000000000000000002222222222222222222222222222222222222222"),
		},
		Data: data,
	}
}

// A honest backrun: one victim tx whose internal multi-hop routes through the same
// pool several times in one direction, followed by independent backrun txs in the
// opposite direction. The per-tx swaps of the victim must collapse to a single net
// leg, so the bundle is [T, F, F, F, F] — not a sandwich.
func TestDetectSandwichForBundle_BackrunNotFlagged(t *testing.T) {
	pool := common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD")

	victimTx := []*types.Log{
		v3SwapLog(pool, 100, -90),
		v3SwapLog(pool, 100, -90),
		v3SwapLog(pool, 100, -90),
		v3SwapLog(pool, 100, -90),
	}
	backrun := func() []*types.Log { return []*types.Log{v3SwapLog(pool, -100, 90)} }

	bundle := [][]*types.Log{victimTx, backrun(), backrun(), backrun(), backrun()}

	if err := DetectSandwichForBundle(bundle); err != nil {
		t.Fatalf("honest backrun must not be flagged as sandwich, got: %v", err)
	}
}

// A classic sandwich keeps front-run and back-run in separate transactions around
// the victim, so per-tx collapse leaves [T, T, F] intact and it is still detected.
func TestDetectSandwichForBundle_ClassicStillDetected(t *testing.T) {
	pool := common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD")

	frontRun := []*types.Log{v3SwapLog(pool, 100, -90)} // buy (T)
	victim := []*types.Log{v3SwapLog(pool, 100, -90)}   // buy (T)
	backRun := []*types.Log{v3SwapLog(pool, -100, 90)}  // sell (F)

	bundle := [][]*types.Log{frontRun, victim, backRun}

	if err := DetectSandwichForBundle(bundle); err == nil {
		t.Fatal("classic 3-tx sandwich must still be detected")
	}
}

// --- Regression: a directional Sell-Sell-Buy that fails asset conservation is not a sandwich ---

// signed256 encodes a signed big.Int as a 32-byte big-endian two's-complement word.
func signed256(v *big.Int) []byte {
	b := new(big.Int).Set(v)
	if b.Sign() < 0 {
		b.Add(new(big.Int).Lsh(big.NewInt(1), 256), b)
	}
	out := make([]byte, 32)
	b.FillBytes(out)
	return out
}

// pancakeV4Log builds a PancakeV4 Swap log (trader-perspective: amount0<0, amount1>0 => token0->token1).
func pancakeV4Log(poolID common.Hash, amount0, amount1 *big.Int) *types.Log {
	data := make([]byte, 224)
	copy(data[0:32], signed256(amount0))
	copy(data[32:64], signed256(amount1))
	return &types.Log{
		Topics: []common.Hash{
			common.HexToHash("0x04206ad2b7c0f463bff3dd4f33c5735b0f2957a351e4f79763a4fa9e775dd237"),
			poolID,
			common.HexToHash("0x0000000000000000000000005f5e8660d388db53a57b0650ab1565d95a21297f"),
		},
		Data: data,
	}
}

// Reproduces production bundle 0x9e62...4062 on PancakeV4 pool 0xf6170...: searcher A's
// incidental sell, then searcher B's multi-leg arbitrage (sell then buy back). The
// directions are Sell-Sell-Buy, but the back-run buys 11.11e18 token0 while the only
// earlier sell is A's 7.09e18 — they do not conserve, so no victim is bracketed and this
// must not be flagged. (Was a false positive under direction-only detection.)
func TestDetectSandwichForBundle_CrossTraderArbNotFlagged(t *testing.T) {
	pool := common.HexToHash("0xf6170c9b48765c56dae252b10e87e9ac51330846000000000000000000000000")
	bn := func(s string) *big.Int { v, _ := new(big.Int).SetString(s, 10); return v }
	bundle := [][]*types.Log{
		{pancakeV4Log(pool, bn("-7094659767506153562"), bn("26428545600792617964"))},  // A: sell token1->token0
		{pancakeV4Log(pool, bn("-15570669439182987264"), bn("57998528022014499813"))}, // B: sell token1->token0
		{pancakeV4Log(pool, bn("11110624239951633190"), bn("-41393089742295897788"))}, // B: buy token0->token1
	}
	if err := DetectSandwichForBundle(bundle); err != nil {
		t.Fatalf("cross-trader arbitrage (no conserving bracket) must not be flagged, got: %v", err)
	}
}

// A clean PancakeV4 sandwich whose back-run is split across two transactions: front-run
// acquires 1000 token1, two back-runs dispose 500 token1 each. The pairwise front/back
// never matches, but the conservation check sums the split back-run and still detects it.
func TestDetectSandwichForBundle_SplitBackrunStillDetected(t *testing.T) {
	pool := common.HexToHash("0xabcdef0000000000000000000000000000000000000000000000000000000000")
	bn := func(s string) *big.Int { v, _ := new(big.Int).SetString(s, 10); return v }
	bundle := [][]*types.Log{
		// front-run: buy token1 (amount0<0, amount1>0), acquires 1000 token1
		{pancakeV4Log(pool, bn("-500000000000000000000"), bn("1000000000000000000000"))},
		// victim: also buys token1
		{pancakeV4Log(pool, bn("-250000000000000000000"), bn("480000000000000000000"))},
		// back-run split #1: sell token1 (amount0>0, amount1<0), disposes 500 token1
		{pancakeV4Log(pool, bn("260000000000000000000"), bn("-500000000000000000000"))},
		// back-run split #2: sell token1, disposes 500 token1 -> 500+500 == front 1000
		{pancakeV4Log(pool, bn("260000000000000000000"), bn("-500000000000000000000"))},
	}
	if err := DetectSandwichForBundle(bundle); err == nil {
		t.Fatal("sandwich with a split back-run must still be detected")
	}
}

// A transaction whose majority swap direction is token0->token1 but whose NET token1
// change is negative (it really sold token1) must not be counted as a front-run that
// "bought" token1. tx1 below has 2 tiny buys + 1 big sell and nets dT0=+30, dT1=-96;
// if the sign were dropped via Abs it would falsely conserve against tx3's sell of 96 token1.
func TestDetectSandwichForBundle_FoldedDirectionMismatchNotFlagged(t *testing.T) {
	pool := common.HexToHash("0x1111111111111111111111111111111111111111000000000000000000000000")
	pairAddr := common.BytesToAddress(pool[:20])
	bundle := [][]*types.Log{
		{ // tx1: 2 tiny buys (+2,+2) + 1 large sell (-100) -> net dT0=+30, dT1=-96 (net sell)
			pancakeV4Log(pool, big.NewInt(-10), big.NewInt(2)),
			pancakeV4Log(pool, big.NewInt(-10), big.NewInt(2)),
			pancakeV4Log(pool, big.NewInt(50), big.NewInt(-100)),
		},
		{pancakeV4Log(pool, big.NewInt(-30), big.NewInt(50))}, // tx2: clean buy (would-be victim)
		{pancakeV4Log(pool, big.NewInt(48), big.NewInt(-96))}, // tx3: sells 96 token1
	}
	leg0 := legsPerPool(bundle[0])[pairAddr]
	if !leg0.dirs.token0To1 || !leg0.dirs.token1To0 || leg0.dT0.Cmp(big.NewInt(30)) != 0 || leg0.dT1.Cmp(big.NewInt(-96)) != 0 {
		t.Fatalf("unexpected tx1 leg: %+v", leg0)
	}
	if err := DetectSandwichForBundle(bundle); err != nil {
		t.Fatalf("a leg whose net asset direction contradicts its folded direction must not conserve, got: %v", err)
	}
}

// The same signed-flow constraint must apply to the victim. A sandwiched victim is a
// buyer that ends up holding more of the asset; a middle leg that has 2 tiny buys + 1
// big sell nets dT0=+30, dT1=-96 (net-sells token1) and is not being sandwiched.
func TestDetectSandwichForBundle_FoldedVictimMismatchNotFlagged(t *testing.T) {
	pool := common.HexToHash("0x2222222222222222222222222222222222222222000000000000000000000000")
	pairAddr := common.BytesToAddress(pool[:20])
	bundle := [][]*types.Log{
		{pancakeV4Log(pool, big.NewInt(-48), big.NewInt(96))}, // front: clean buy of 96 token1
		{ // middle: 2 tiny buys + 1 big sell -> net dT0=+30, dT1=-96 (net sell)
			pancakeV4Log(pool, big.NewInt(-10), big.NewInt(2)),
			pancakeV4Log(pool, big.NewInt(-10), big.NewInt(2)),
			pancakeV4Log(pool, big.NewInt(50), big.NewInt(-100)),
		},
		{pancakeV4Log(pool, big.NewInt(48), big.NewInt(-96))}, // back: sells 96 token1
	}
	leg1 := legsPerPool(bundle[1])[pairAddr]
	if !leg1.dirs.token0To1 || !leg1.dirs.token1To0 || leg1.dT0.Cmp(big.NewInt(30)) != 0 || leg1.dT1.Cmp(big.NewInt(-96)) != 0 {
		t.Fatalf("unexpected middle leg: %+v", leg1)
	}
	if err := DetectSandwichForBundle(bundle); err != nil {
		t.Fatalf("a victim whose net asset direction contradicts its folded direction must not conserve, got: %v", err)
	}
}

// And to the back-run: a leg with 2 tiny sells + 1 large buy nets dT0=-48, dT1=+96
// (net-bought token1) and has not disposed of anything, so it cannot be the back-run.
func TestDetectSandwichForBundle_FoldedBackrunMismatchNotFlagged(t *testing.T) {
	pool := common.HexToHash("0x3333333333333333333333333333333333333333000000000000000000000000")
	pairAddr := common.BytesToAddress(pool[:20])
	bundle := [][]*types.Log{
		{pancakeV4Log(pool, big.NewInt(-48), big.NewInt(96))}, // front: clean buy of 96 token1
		{pancakeV4Log(pool, big.NewInt(-25), big.NewInt(50))}, // victim: clean buy of 50 token1
		{ // back: 2 tiny sells (-2,-2) + 1 large buy (+100) -> net dT0=-48, dT1=+96 (net buy)
			pancakeV4Log(pool, big.NewInt(1), big.NewInt(-2)),
			pancakeV4Log(pool, big.NewInt(1), big.NewInt(-2)),
			pancakeV4Log(pool, big.NewInt(-50), big.NewInt(100)),
		},
	}
	leg2 := legsPerPool(bundle[2])[pairAddr]
	if !leg2.dirs.token0To1 || !leg2.dirs.token1To0 || leg2.dT0.Cmp(big.NewInt(-48)) != 0 || leg2.dT1.Cmp(big.NewInt(96)) != 0 {
		t.Fatalf("unexpected back leg: %+v", leg2)
	}
	if err := DetectSandwichForBundle(bundle); err != nil {
		t.Fatalf("a back-run whose net asset direction contradicts its folded direction must not conserve, got: %v", err)
	}
}

// A real sandwich preceded by an unrelated same-direction trade must still be detected.
// An incidental third-party buy (50) sits before the attacker's front-run (buy 100); the
// attacker then unwinds exactly 100 in the back-run around the victim. Conservation must
// match the front-run nearest the victim (100) against the back-run (100) and ignore the
// incidental earlier buy — summing every same-direction leg before the victim (150) would
// miss this and hand the attacker a one-swap evasion.
func TestDetectSandwichForBundle_LeadingIncidentalFrontStillDetected(t *testing.T) {
	pool := common.HexToHash("0xaaaa111111111111111111111111111111111111000000000000000000000000")
	pairAddr := common.BytesToAddress(pool[:20])
	bundle := [][]*types.Log{
		{pancakeV4Log(pool, big.NewInt(-25), big.NewInt(50))},  // incidental third-party buy of 50 token1
		{pancakeV4Log(pool, big.NewInt(-50), big.NewInt(100))}, // attacker front-run: buy 100 token1
		{pancakeV4Log(pool, big.NewInt(-20), big.NewInt(40))},  // victim: buy 40 token1
		{pancakeV4Log(pool, big.NewInt(50), big.NewInt(-100))}, // attacker back-run: sell 100 token1
	}
	front := legsPerPool(bundle[1])[pairAddr]
	back := legsPerPool(bundle[3])[pairAddr]
	if !front.dirs.token0To1 || front.dirs.token1To0 || front.dT0.Cmp(big.NewInt(-50)) != 0 || front.dT1.Cmp(big.NewInt(100)) != 0 {
		t.Fatalf("unexpected front leg: %+v", front)
	}
	if back.dirs.token0To1 || !back.dirs.token1To0 || back.dT0.Cmp(big.NewInt(50)) != 0 || back.dT1.Cmp(big.NewInt(-100)) != 0 {
		t.Fatalf("unexpected back leg: %+v", back)
	}
	if err := DetectSandwichForBundle(bundle); err == nil {
		t.Fatal("a sandwich preceded by an incidental same-direction trade must still be detected")
	}
}

// The symmetric case: a real sandwich followed by an unrelated same-direction trade must
// still be detected. The attacker unwinds exactly 100 (back-run) right after the victim;
// an incidental later sell (50) must not inflate the back-run total past tolerance.
func TestDetectSandwichForBundle_TrailingIncidentalBackStillDetected(t *testing.T) {
	pool := common.HexToHash("0xbbbb222222222222222222222222222222222222000000000000000000000000")
	pairAddr := common.BytesToAddress(pool[:20])
	bundle := [][]*types.Log{
		{pancakeV4Log(pool, big.NewInt(-50), big.NewInt(100))}, // attacker front-run: buy 100 token1
		{pancakeV4Log(pool, big.NewInt(-20), big.NewInt(40))},  // victim: buy 40 token1
		{pancakeV4Log(pool, big.NewInt(50), big.NewInt(-100))}, // attacker back-run: sell 100 token1
		{pancakeV4Log(pool, big.NewInt(25), big.NewInt(-50))},  // incidental third-party sell of 50 token1
	}
	front := legsPerPool(bundle[0])[pairAddr]
	back := legsPerPool(bundle[2])[pairAddr]
	if !front.dirs.token0To1 || front.dirs.token1To0 || front.dT0.Cmp(big.NewInt(-50)) != 0 || front.dT1.Cmp(big.NewInt(100)) != 0 {
		t.Fatalf("unexpected front leg: %+v", front)
	}
	if back.dirs.token0To1 || !back.dirs.token1To0 || back.dT0.Cmp(big.NewInt(50)) != 0 || back.dT1.Cmp(big.NewInt(-100)) != 0 {
		t.Fatalf("unexpected back leg: %+v", back)
	}
	if err := DetectSandwichForBundle(bundle); err == nil {
		t.Fatal("a sandwich followed by an incidental same-direction trade must still be detected")
	}
}

// An opposite-direction trade between two same-direction legs breaks the front-run: the
// two buys (40, 60) are separated by a sell (10) and must NOT be stitched into a 100 that
// conserves against the back-run (sell 100). Each is its own front-run candidate (40, 60),
// neither matches 100, so this must not be flagged.
func TestDetectSandwichForBundle_InterruptedFrontNotStitched(t *testing.T) {
	pool := common.HexToHash("0xcccc333333333333333333333333333333333333000000000000000000000000")
	bundle := [][]*types.Log{
		{pancakeV4Log(pool, big.NewInt(-20), big.NewInt(40))},  // buy 40 token1
		{pancakeV4Log(pool, big.NewInt(5), big.NewInt(-10))},   // sell 10 token1 (interrupts the run)
		{pancakeV4Log(pool, big.NewInt(-30), big.NewInt(60))},  // buy 60 token1
		{pancakeV4Log(pool, big.NewInt(-20), big.NewInt(40))},  // victim: buy 40 token1
		{pancakeV4Log(pool, big.NewInt(50), big.NewInt(-100))}, // sell 100 token1
	}
	if err := DetectSandwichForBundle(bundle); err != nil {
		t.Fatalf("front legs split by an opposite-direction trade must not be stitched, got: %v", err)
	}
}

// The symmetric case on the back side: a back-run interrupted by an opposite-direction
// trade must not be stitched. The sells (60, 40) are separated by a buy (10) and must not
// be summed into a 100 that conserves against the front-run (buy 100).
func TestDetectSandwichForBundle_InterruptedBackNotStitched(t *testing.T) {
	pool := common.HexToHash("0xdddd444444444444444444444444444444444444000000000000000000000000")
	bundle := [][]*types.Log{
		{pancakeV4Log(pool, big.NewInt(-50), big.NewInt(100))}, // buy 100 token1
		{pancakeV4Log(pool, big.NewInt(-15), big.NewInt(30))},  // victim: buy 30 token1
		{pancakeV4Log(pool, big.NewInt(30), big.NewInt(-60))},  // sell 60 token1
		{pancakeV4Log(pool, big.NewInt(-5), big.NewInt(10))},   // buy 10 token1 (interrupts the run)
		{pancakeV4Log(pool, big.NewInt(20), big.NewInt(-40))},  // sell 40 token1
	}
	if err := DetectSandwichForBundle(bundle); err != nil {
		t.Fatalf("back legs split by an opposite-direction trade must not be stitched, got: %v", err)
	}
}

// A many-legged reliable-amount pool must still require conservation rather than reverting
// to direction-only flagging. 17 legs shaped Buy-...-Sell where the front-runs buy 1e6
// token1 each and the lone sell disposes 1 token1 do not conserve and must not be flagged.
func TestDetectSandwichForBundle_OverCapNonConservingNotFlagged(t *testing.T) {
	pool := common.HexToHash("0x4444444444444444444444444444444444444444000000000000000000000000")
	oneM := big.NewInt(1_000_000)
	var bundle [][]*types.Log
	for i := 0; i < 16; i++ { // 16 buys of 1e6 token1 (direction T)
		bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(-500_000), oneM)})
	}
	// one sell of just 1 token1 (direction F) -> 17 legs, has the T,T,F shape but no conservation
	bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(1), big.NewInt(-1))})
	if err := DetectSandwichForBundle(bundle); err != nil {
		t.Fatalf("many-legged pool with the sandwich shape but no conservation must not be flagged, got: %v", err)
	}
}

// On a many-legged pool a genuinely conserving sandwich must still be detected: front buys
// 1000 token1, many victims buy, and the back-run sells 1000 token1 back. 17 legs.
func TestDetectSandwichForBundle_OverCapConservingStillDetected(t *testing.T) {
	pool := common.HexToHash("0x5555555555555555555555555555555555555555000000000000000000000000")
	var bundle [][]*types.Log
	bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(-500), big.NewInt(1000))}) // front: buy 1000 token1
	for i := 0; i < 15; i++ {                                                                     // 15 victim buys
		bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(-20), big.NewInt(40))})
	}
	bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(480), big.NewInt(-1000))}) // back: sell 1000 token1
	if err := DetectSandwichForBundle(bundle); err == nil {
		t.Fatal("many-legged conserving sandwich must still be detected")
	}
}

// A sandwich whose FRONT-RUN is split across two transactions must still be detected:
// front buys 500 + 500 token1, victim buys, back sells 1000 token1; filler buys after the
// victim pad the pool. No single front leg equals the back-run, so only summing the two
// adjacent front legs into one run catches it.
func TestDetectSandwichForBundle_OverCapSplitFrontStillDetected(t *testing.T) {
	pool := common.HexToHash("0x6666666666666666666666666666666666666666000000000000000000000000")
	var bundle [][]*types.Log
	bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(-250), big.NewInt(500))})  // front #1: buy 500 token1
	bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(-250), big.NewInt(500))})  // front #2: buy 500 token1
	bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(-20), big.NewInt(40))})    // victim: buy token1
	bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(480), big.NewInt(-1000))}) // back: sell 1000 token1
	for i := 0; i < 14; i++ {                                                                     // filler buys after victim -> 18 legs
		bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(-5), big.NewInt(10))})
	}
	if err := DetectSandwichForBundle(bundle); err == nil {
		t.Fatal("many-legged sandwich with a split front-run must still be detected")
	}
}

// A pool with the sandwich shape but no conservation must not be flagged just because it
// has many legs. 64 large buys of token1 plus one sell of 1 token1 do not conserve and
// must not be flagged.
func TestDetectSandwichForBundle_ManyLegsNonConservingNotFlagged(t *testing.T) {
	pool := common.HexToHash("0x7777777777777777777777777777777777777777000000000000000000000000")
	var bundle [][]*types.Log
	for i := 0; i < 64; i++ {
		bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(-500_000), big.NewInt(1_000_000))})
	}
	bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(1), big.NewInt(-1))})
	if err := DetectSandwichForBundle(bundle); err != nil {
		t.Fatalf("65-leg non-conserving pool must not be flagged, got: %v", err)
	}
}

// A very large non-conserving pool must not be flagged: the conservation totals never
// match, regardless of how many legs share the sandwich shape.
func TestDetectSandwichForBundle_HardCapNonConservingNotFlagged(t *testing.T) {
	pool := common.HexToHash("0x8888888888888888888888888888888888888888000000000000000000000000")
	var bundle [][]*types.Log
	for i := 0; i < 520; i++ { // many same-direction buy legs
		bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(-500_000), big.NewInt(1_000_000))})
	}
	bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(1), big.NewInt(-1))})
	if err := DetectSandwichForBundle(bundle); err != nil {
		t.Fatalf("very large non-conserving pool must not be flagged, got: %v", err)
	}
}

// A genuinely conserving sandwich on a large pool must still be detected, so padding a
// sandwich with many filler trades cannot hide it: front buys 1000 token1, ~500 filler
// buys, back sells 1000 token1 back.
func TestDetectSandwichForBundle_LargeConservingStillDetected(t *testing.T) {
	pool := common.HexToHash("0x9999999999999999999999999999999999999999000000000000000000000000")
	var bundle [][]*types.Log
	bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(-500), big.NewInt(1000))}) // front: buy 1000 token1
	for i := 0; i < 500; i++ {                                                                    // filler buys (502 legs total)
		bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(-5), big.NewInt(10))})
	}
	bundle = append(bundle, []*types.Log{pancakeV4Log(pool, big.NewInt(480), big.NewInt(-1000))}) // back: sell 1000 token1
	if err := DetectSandwichForBundle(bundle); err == nil {
		t.Fatal("a conserving sandwich padded with filler trades must still be detected")
	}
}

// --- Regression: collapse must rely only on direction, not per-protocol amounts ---

const (
	fourMemeBuySig  = "0x7db52723a3b2cdd6164364b3b766e65e540d7be48ffa89582956d8eaebe62942"
	fourMemeSellSig = "0x0a5575b3648bae2210cee56bf33254cc1ddfbc7bf637c0af2ac18b14fb1bae19"
)

// fourMemeSwapLog builds a FourMeme swap log. FourMeme's AmountIn/AmountOut both
// return 0, so any amount-based net direction would silently drop these swaps.
func fourMemeSwapLog(token common.Address, buy bool) *types.Log {
	sig := fourMemeSellSig
	if buy {
		sig = fourMemeBuySig
	}
	data := make([]byte, 256)        // 8 non-indexed static words for TokenPurchase / TokenSale
	copy(data[12:32], token.Bytes()) // address occupies the low 20 bytes
	return &types.Log{
		Topics: []common.Hash{common.HexToHash(sig)},
		Data:   data,
	}
}

// FourMeme reports direction via IsToken0To1 only; a buy-buy-sell across three
// separate transactions must still be detected.
func TestDetectSandwichForBundle_FourMemeStillDetected(t *testing.T) {
	token := common.HexToAddress("0x000000000000000000000000000000000000dEaD")
	bundle := [][]*types.Log{
		{fourMemeSwapLog(token, true)},  // buy  (T)
		{fourMemeSwapLog(token, true)},  // buy  (T)
		{fourMemeSwapLog(token, false)}, // sell (F)
	}
	if err := DetectSandwichForBundle(bundle); err == nil {
		t.Fatal("FourMeme buy-buy-sell sandwich must still be detected")
	}
}

// dodoSwapLog builds a valid DODO swap log (1 topic, 192-byte data). tokenFrom<tokenTo => token0->token1 (T).
func dodoSwapLog(from, to common.Address, amountFrom, amountTo int64) *types.Log {
	data := make([]byte, 192) // fromToken, toToken, fromAmount, toAmount, trader, receiver
	copy(data[12:32], from.Bytes())
	copy(data[44:64], to.Bytes())
	big.NewInt(amountFrom).FillBytes(data[64:96])
	big.NewInt(amountTo).FillBytes(data[96:128])
	return &types.Log{
		Topics: []common.Hash{common.HexToHash("0xc2c0245e056d5fb095f04cd6373bc770802ebd1e6c918eb78fdef843cdb37b0f")},
		Data:   data,
	}
}

// DODO's AmountIn/AmountOut are indexed by token0/token1, not input/output, so an
// amount-based net misattributes a reverse swap's token1 amount as token0 output.
// A single transaction that round-trips the same DODO pool must net to no signal,
// leaving [T, T] which is not a sandwich.
func TestDetectSandwichForBundle_DodoRoundTripNotFlagged(t *testing.T) {
	a := common.HexToAddress("0x0000000000000000000000000000000000000001")
	b := common.HexToAddress("0x0000000000000000000000000000000000000002")
	roundTrip := []*types.Log{
		dodoSwapLog(a, b, 1000, 5), // T (token0 -> token1)
		dodoSwapLog(b, a, 5, 1000), // F (token1 -> token0), nets to a tie
	}
	buy := func() []*types.Log { return []*types.Log{dodoSwapLog(a, b, 10, 1)} } // T

	bundle := [][]*types.Log{roundTrip, buy(), buy()}
	if err := DetectSandwichForBundle(bundle); err != nil {
		t.Fatalf("DODO round-trip + two buys [_,T,T] must not be flagged, got: %v", err)
	}
}

// hasDirectionalPattern is the direction-only fallback for unreliable pools (DODO,
// FourMeme); this pins its Buy-Buy-Sell / Sell-Sell-Buy detection including mixed
// per-transaction direction sets (upstream PR #7 semantics).
func TestHasDirectionalPattern(t *testing.T) {
	T := swapDirections{token0To1: true}
	F := swapDirections{token1To0: true}
	B := swapDirections{token0To1: true, token1To0: true}
	cases := []struct {
		name string
		dirs []swapDirections
		want bool
	}{
		{"buy-buy-sell", []swapDirections{T, T, F}, true},
		{"sell-sell-buy", []swapDirections{F, F, T}, true},
		{"too-short", []swapDirections{T, F}, false},
		{"buy-sell-buy", []swapDirections{T, F, T}, false},
		{"all-buys", []swapDirections{T, T, T}, false},
		{"all-sells", []swapDirections{F, F, F}, false},
		{"backrun-shape", []swapDirections{T, F, F, F, F}, false},
		{"interrupted-ssb", []swapDirections{F, T, F, T, T}, true}, // testCase2 directions
		{"pattern-deep-in", []swapDirections{F, F, F, F, T}, true},
		{"empty", nil, false},
		// Mixed-direction cases (upstream PR #7)
		{"mixed-front-bbs", []swapDirections{B, T, F}, true},
		{"mixed-victim-bbs", []swapDirections{T, B, F}, true},
		{"mixed-back-bbs", []swapDirections{T, T, B}, true},
		{"mixed-front-ssb", []swapDirections{B, F, T}, true},
		{"mixed-back-ssb", []swapDirections{F, F, B}, true},
		{"mixed-all-three", []swapDirections{B, B, B}, true},
		{"mixed-two-tx-only", []swapDirections{T, B}, false},
		{"mixed-two-tx-both", []swapDirections{B, B}, false},
		{"mixed-roundtrip-two-buys", []swapDirections{B, T, T}, false},
		{"mixed-roundtrip-two-sells", []swapDirections{B, F, F}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := hasDirectionalPattern(c.dirs); got != c.want {
				t.Errorf("hasDirectionalPattern(%+v) = %v, want %v", c.dirs, got, c.want)
			}
		})
	}
}

// Exhaustively verifies that O(n) hasDirectionalPattern matches upstream PR #7's O(n^3)
// triple-loop definition over every possible sequence of 2-bit swapDirections up to n=6.
func TestHasDirectionalPattern_ExhaustiveEquivalence(t *testing.T) {
	reference := func(directions []swapDirections) bool {
		n := len(directions)
		for i := 0; i < n-2; i++ {
			for j := i + 1; j < n-1; j++ {
				for k := j + 1; k < n; k++ {
					if directions[i].token0To1 && directions[j].token0To1 && directions[k].token1To0 {
						return true
					}
					if directions[i].token1To0 && directions[j].token1To0 && directions[k].token0To1 {
						return true
					}
				}
			}
		}
		return false
	}
	alphabet := []swapDirections{
		{false, false},
		{true, false},
		{false, true},
		{true, true},
	}
	for n := 0; n <= 6; n++ {
		seq := make([]swapDirections, n)
		var walk func(pos int)
		walk = func(pos int) {
			if pos == n {
				got := hasDirectionalPattern(seq)
				want := reference(seq)
				if got != want {
					t.Fatalf("mismatch for %+v: got %v, want %v", seq, got, want)
				}
				return
			}
			for _, d := range alphabet {
				seq[pos] = d
				walk(pos + 1)
			}
		}
		walk(0)
	}
}

// --- Regression: upstream PR #7 (mixed directions) x PR #2 (asset conservation) ---

// v3SwapLogBig builds a valid PancakeV3 Swap log (3 topics, 224-byte data) from arbitrary signed big.Int amounts.
func v3SwapLogBig(pool common.Address, amount0, amount1 *big.Int) *types.Log {
	data := make([]byte, 224)
	copy(data[0:32], signed256(amount0))
	copy(data[32:64], signed256(amount1))
	return &types.Log{
		Address: pool,
		Topics: []common.Hash{
			common.HexToHash(v3SwapSig),
			common.HexToHash("0x0000000000000000000000001111111111111111111111111111111111111111"),
			common.HexToHash("0x0000000000000000000000002222222222222222222222222222222222222222"),
		},
		Data: data,
	}
}

// 1. Mixed-direction dust swaps (1v1 tie and 1v2+ majority flip) on Front, Back, or
// both ends must STILL be detected when net asset conservation holds.
func TestDetectSandwichForBundle_MixedDirectionDustDetected(t *testing.T) {
	pool := common.HexToHash("0x1001000000000000000000000000000000000001000000000000000000000000")

	buy := func(a0, a1 int64) *types.Log { return pancakeV4Log(pool, big.NewInt(-a0), big.NewInt(a1)) }
	sell := func(a0, a1 int64) *types.Log { return pancakeV4Log(pool, big.NewInt(a0), big.NewInt(-a1)) }

	cases := []struct {
		name   string
		bundle [][]*types.Log
	}{
		{
			name: "front-1v1-tie-bbs",
			bundle: [][]*types.Log{
				{buy(500, 1000), sell(1, 2)}, // 1 large buy + 1 dust sell -> net dT1=+998, dT0=-499
				{buy(200, 400)},
				{sell(510, 1000)},
			},
		},
		{
			name: "front-1v2-flip-bbs",
			bundle: [][]*types.Log{
				{buy(500, 1000), sell(1, 2), sell(1, 2)}, // 1 large buy + 2 dust sells -> net dT1=+996
				{buy(200, 400)},
				{sell(510, 1000)},
			},
		},
		{
			name: "front-1v3-flip-ssb",
			bundle: [][]*types.Log{
				{sell(1000, 500), buy(2, 1), buy(2, 1), buy(2, 1)}, // net dT0=+994, dT1=-497
				{sell(400, 200)},
				{buy(1000, 510)},
			},
		},
		{
			name: "back-1v1-tie-bbs",
			bundle: [][]*types.Log{
				{buy(500, 1000)},
				{buy(200, 400)},
				{sell(510, 1000), buy(1, 2)}, // 1 large sell + 1 dust buy -> net dT1=-998
			},
		},
		{
			name: "back-1v2-flip-bbs",
			bundle: [][]*types.Log{
				{buy(500, 1000)},
				{buy(200, 400)},
				{sell(510, 1000), buy(1, 2), buy(1, 2)}, // 1 large sell + 2 dust buys -> net dT1=-996
			},
		},
		{
			name: "back-1v2-flip-ssb",
			bundle: [][]*types.Log{
				{sell(1000, 500)},
				{sell(400, 200)},
				{buy(1000, 510), sell(2, 1), sell(2, 1)}, // net dT0=-996
			},
		},
		{
			name: "both-ends-1v1-tie",
			bundle: [][]*types.Log{
				{buy(500, 1000), sell(1, 2)},
				{buy(200, 400)},
				{sell(510, 1000), buy(1, 2)},
			},
		},
		{
			name: "both-ends-and-victim-1v2-flip",
			bundle: [][]*types.Log{
				{buy(500, 1000), sell(1, 2), sell(1, 2)},
				{buy(200, 400), sell(1, 2), sell(1, 2)},
				{sell(510, 1000), buy(1, 2), buy(1, 2), buy(1, 2)},
			},
		},
		{
			name: "v3-front-and-back-1v2-dust-detected",
			bundle: [][]*types.Log{
				{
					v3SwapLog(common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD"), 500, -1000),
					v3SwapLog(common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD"), -1, 2),
					v3SwapLog(common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD"), -1, 2),
				},
				{v3SwapLog(common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD"), 200, -400)},
				{
					v3SwapLog(common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD"), -510, 1000),
					v3SwapLog(common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD"), 1, -2),
					v3SwapLog(common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD"), 1, -2),
				},
			},
		},
		{
			name: "front-medium-reverse-matches-net-carried-inventory",
			bundle: [][]*types.Log{
				// Front buys 1000 and immediately sells 400 -> carries +600 token1 across victim.
				{buy(500, 1000), sell(199, 400)},
				{buy(150, 300)},
				{sell(310, 600)}, // Unwinds the exact 600 net inventory.
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := DetectSandwichForBundle(c.bundle); err == nil {
				t.Fatalf("%s: mixed-direction dust sandwich with conservation must be detected", c.name)
			}
		})
	}
}

// Unreliable-amount pools (FourMeme and DODO) must also catch 1v1 tie and 1v2+ dust
// reverse swaps via the 2-bit swapDirections fallback.
func TestDetectSandwichForBundle_UnreliablePoolsMixedDirectionDustDetected(t *testing.T) {
	token := common.HexToAddress("0x000000000000000000000000000000000000f00d")
	a := common.HexToAddress("0x0000000000000000000000000000000000000011")
	b := common.HexToAddress("0x0000000000000000000000000000000000000022")

	cases := []struct {
		name   string
		bundle [][]*types.Log
	}{
		{
			name: "fourmeme-front-1v1-tie",
			bundle: [][]*types.Log{
				{fourMemeSwapLog(token, true), fourMemeSwapLog(token, false)},
				{fourMemeSwapLog(token, true)},
				{fourMemeSwapLog(token, false)},
			},
		},
		{
			name: "fourmeme-front-1v2-flip",
			bundle: [][]*types.Log{
				{fourMemeSwapLog(token, true), fourMemeSwapLog(token, false), fourMemeSwapLog(token, false)},
				{fourMemeSwapLog(token, true)},
				{fourMemeSwapLog(token, false)},
			},
		},
		{
			name: "fourmeme-back-1v2-flip",
			bundle: [][]*types.Log{
				{fourMemeSwapLog(token, true)},
				{fourMemeSwapLog(token, true)},
				{fourMemeSwapLog(token, false), fourMemeSwapLog(token, true), fourMemeSwapLog(token, true)},
			},
		},
		{
			name: "dodo-both-ends-mixed",
			bundle: [][]*types.Log{
				{dodoSwapLog(a, b, 1000, 500), dodoSwapLog(b, a, 1, 2), dodoSwapLog(b, a, 1, 2)},
				{dodoSwapLog(a, b, 200, 100)},
				{dodoSwapLog(b, a, 500, 1000), dodoSwapLog(a, b, 2, 1)},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := DetectSandwichForBundle(c.bundle); err == nil {
				t.Fatalf("%s: unreliable pool dust sandwich must be detected", c.name)
			}
		})
	}
}

// 2. Mixed-direction swaps that fail asset conservation (multi-user same-direction buys
// followed by an honest bidirectional arbitrage backrun, or self-hedging round-trips)
// must NOT be falsely flagged.
func TestDetectSandwichForBundle_MixedDirectionNonConservingNotFlagged(t *testing.T) {
	pool := common.HexToHash("0x2002000000000000000000000000000000000002000000000000000000000000")

	buy := func(a0, a1 int64) *types.Log { return pancakeV4Log(pool, big.NewInt(-a0), big.NewInt(a1)) }
	sell := func(a0, a1 int64) *types.Log { return pancakeV4Log(pool, big.NewInt(a0), big.NewInt(-a1)) }

	cases := []struct {
		name   string
		bundle [][]*types.Log
	}{
		{
			name: "multi-user-buys-plus-self-hedging-equal-roundtrip-backrun",
			bundle: [][]*types.Log{
				{buy(50, 100)},                // user A buys 100 token1
				{buy(40, 80)},                 // user B buys 80 token1
				{buy(50, 100), sell(49, 100)}, // bidirectional arb: net dT1=0, dT0=-1 (fee loss)
			},
		},
		{
			name: "multi-user-buys-plus-non-conserving-bidirectional-arb-backrun",
			bundle: [][]*types.Log{
				// Simulates multi-trigger honest bidirectional arb backrun (e.g. block 142440113 / 0x50282d18 shape):
				// users buy 100 and 200; arb backrun trades both directions with net sell 240 (does not conserve with 100).
				{buy(50, 100)},
				{buy(100, 200)},
				{buy(10, 20), sell(130, 260)}, // net dT1=-240, dT0=+120
			},
		},
		{
			name: "multi-user-buys-plus-net-buying-bidirectional-tx",
			bundle: [][]*types.Log{
				{buy(50, 100)},
				{buy(40, 80)},
				{sell(5, 10), buy(55, 110)}, // exhibits both dirs, but net buys +100 token1
			},
		},
		{
			name: "self-hedging-roundtrip-in-front-not-frontrun",
			bundle: [][]*types.Log{
				{buy(50, 100), sell(49, 100)}, // net dT1=0, dT0=-1 -> cannot be front-run
				{buy(25, 50)},
				{sell(50, 100)},
			},
		},
		{
			name: "fee-loss-roundtrip-in-both-tokens-cannot-match-small-front",
			bundle: [][]*types.Log{
				// Earlier small buys of token0 (Sell-Sell-Buy candidate of size 3 token0):
				{sell(3, 6)},
				{sell(5, 10)},
				// Large round-trip whose fee loss yields dT0=-3, dT1=-1 (both <= 0):
				// must NOT be treated as a back-run disposing 3 token0.
				{buy(500, 1000), sell(497, 1001)},
			},
		},
		{
			name: "zero-asset-delta-fee-loss-roundtrip-cannot-match-small-front",
			bundle: [][]*types.Log{
				{sell(3, 6)},
				{sell(5, 10)},
				// Exact token1 round-trip with dT0=-3, dT1=0 (not a net token0->token1 buy):
				{buy(500, 1000), sell(497, 1000)},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := DetectSandwichForBundle(c.bundle); err != nil {
				t.Fatalf("%s: non-conserving mixed-direction bundle must not be flagged, got: %v", c.name, err)
			}
		})
	}
}

// 3. Contiguous-run matching interaction with mixed-direction legs and round-trips.
func TestDetectSandwichForBundle_ContiguousRunWithMixedDirections(t *testing.T) {
	pool := common.HexToHash("0x3003000000000000000000000000000000000003000000000000000000000000")

	buy := func(a0, a1 int64) *types.Log { return pancakeV4Log(pool, big.NewInt(-a0), big.NewInt(a1)) }
	sell := func(a0, a1 int64) *types.Log { return pancakeV4Log(pool, big.NewInt(a0), big.NewInt(-a1)) }

	t.Run("split-front-with-dust-detected", func(t *testing.T) {
		bundle := [][]*types.Log{
			{buy(250, 500), sell(1, 2), sell(1, 2)}, // net +496 token1
			{buy(250, 500), sell(1, 2)},             // net +498 token1 -> run sum 994
			{buy(150, 300)},                         // victim
			{sell(510, 1000), buy(1, 2), buy(1, 2)}, // net -996 token1
		}
		if err := DetectSandwichForBundle(bundle); err == nil {
			t.Fatal("split front-run with dust reverse swaps must still be detected")
		}
	})

	t.Run("roundtrip-interrupts-front-run-not-stitched", func(t *testing.T) {
		bundle := [][]*types.Log{
			{buy(20, 40)},                 // buy 40
			{buy(50, 100), sell(49, 100)}, // neutral round-trip (dT1=0) interrupts the run
			{buy(30, 60)},                 // buy 60
			{buy(20, 40)},                 // victim
			{sell(50, 100)},               // sell 100: must not match 40+60 across round-trip
		}
		if err := DetectSandwichForBundle(bundle); err != nil {
			t.Fatalf("front legs separated by a neutral round-trip must not be stitched, got: %v", err)
		}
	})

	t.Run("leading-gap-roundtrip-skipped", func(t *testing.T) {
		bundle := [][]*types.Log{
			{buy(50, 100), sell(1, 2)},    // front-run (+98) with 1v1 dust
			{buy(50, 100), sell(49, 100)}, // unrelated neutral round-trip in leading gap
			{buy(20, 40)},                 // victim
			{sell(50, 100)},               // back-run (-100)
		}
		if err := DetectSandwichForBundle(bundle); err == nil {
			t.Fatal("neutral round-trip in leading gap between front-run and victim must not hide sandwich")
		}
	})
}

// 4. Multi-pool coexistence: a clean pool and a sandwiched pool in the same bundle.
func TestDetectSandwichForBundle_MultiPoolCoexistence(t *testing.T) {
	poolClean := common.HexToHash("0x4004000000000000000000000000000000000004000000000000000000000000")
	poolAttack := common.HexToHash("0x5005000000000000000000000000000000000005000000000000000000000000")

	t.Run("clean-arb-pool-plus-dust-sandwich-pool-detected", func(t *testing.T) {
		bundle := [][]*types.Log{
			{
				pancakeV4Log(poolClean, big.NewInt(-50), big.NewInt(100)),
				pancakeV4Log(poolAttack, big.NewInt(-500), big.NewInt(1000)),
				pancakeV4Log(poolAttack, big.NewInt(1), big.NewInt(-2)),
				pancakeV4Log(poolAttack, big.NewInt(1), big.NewInt(-2)),
			},
			{
				pancakeV4Log(poolClean, big.NewInt(-40), big.NewInt(80)),
				pancakeV4Log(poolAttack, big.NewInt(-200), big.NewInt(400)),
			},
			{
				pancakeV4Log(poolClean, big.NewInt(-50), big.NewInt(100)),
				pancakeV4Log(poolClean, big.NewInt(49), big.NewInt(-100)),
				pancakeV4Log(poolAttack, big.NewInt(510), big.NewInt(-1000)),
				pancakeV4Log(poolAttack, big.NewInt(-1), big.NewInt(2)),
			},
		}
		err := DetectSandwichForBundle(bundle)
		if err == nil {
			t.Fatal("sandwich on poolAttack must be detected alongside clean poolClean")
		}
		wantAddr := common.BytesToAddress(poolAttack[:20]).Hex()
		if !strings.Contains(err.Error(), wantAddr) {
			t.Fatalf("expected poolAttack (%s) to be flagged, got: %v", wantAddr, err)
		}
	})

	t.Run("two-non-conserving-pools-not-flagged", func(t *testing.T) {
		bundle := [][]*types.Log{
			{
				pancakeV4Log(poolClean, big.NewInt(-50), big.NewInt(100)),
				pancakeV4Log(poolAttack, big.NewInt(-50), big.NewInt(100)),
			},
			{
				pancakeV4Log(poolClean, big.NewInt(-40), big.NewInt(80)),
				pancakeV4Log(poolAttack, big.NewInt(-100), big.NewInt(200)),
			},
			{
				pancakeV4Log(poolClean, big.NewInt(-50), big.NewInt(100)),
				pancakeV4Log(poolClean, big.NewInt(49), big.NewInt(-100)),
				pancakeV4Log(poolAttack, big.NewInt(150), big.NewInt(-300)),
			},
		}
		if err := DetectSandwichForBundle(bundle); err != nil {
			t.Fatalf("two non-conserving pools must not be flagged, got: %v", err)
		}
	})
}

// 5. Large uint256/int256 values, tolerance boundaries, zero/empty/nil inputs, and
// big.Int immutability.
func TestDetectSandwichForBundle_LargeNumbersAndExtremeInputs(t *testing.T) {
	pool := common.HexToAddress("0x6006000000000000000000000000000000000006")
	bigBase := new(big.Int).Lsh(big.NewInt(1), 240) // ~1.76e72, well above uint64/int128
	negBigBase := new(big.Int).Neg(bigBase)
	halfBig := new(big.Int).Rsh(bigBase, 1)
	negHalfBig := new(big.Int).Neg(halfBig)

	t.Run("huge-int256-conserving-with-dust-detected", func(t *testing.T) {
		bundle := [][]*types.Log{
			{
				v3SwapLogBig(pool, halfBig, negBigBase),
				v3SwapLogBig(pool, big.NewInt(-1), big.NewInt(2)),
				v3SwapLogBig(pool, big.NewInt(-1), big.NewInt(2)),
			},
			{v3SwapLogBig(pool, big.NewInt(1000), big.NewInt(-2000))},
			{
				v3SwapLogBig(pool, negHalfBig, bigBase),
				v3SwapLogBig(pool, big.NewInt(1), big.NewInt(-2)),
			},
		}
		if err := DetectSandwichForBundle(bundle); err == nil {
			t.Fatal("huge int256 conserving sandwich with dust swaps must be detected without overflow")
		}
	})

	t.Run("huge-int256-non-conserving-not-flagged", func(t *testing.T) {
		// Back-run is 2x front-run (50% mismatch > 15% tolerance).
		twiceBig := new(big.Int).Lsh(bigBase, 1)
		bundle := [][]*types.Log{
			{v3SwapLogBig(pool, halfBig, negBigBase)},
			{v3SwapLogBig(pool, big.NewInt(1000), big.NewInt(-2000))},
			{v3SwapLogBig(pool, negBigBase, twiceBig)},
		}
		if err := DetectSandwichForBundle(bundle); err != nil {
			t.Fatalf("huge int256 non-conserving bundle must not be flagged, got: %v", err)
		}
	})

	t.Run("exact-15pct-tolerance-boundary", func(t *testing.T) {
		p4 := common.HexToHash("0x7007000000000000000000000000000000000007000000000000000000000000")
		// token1: 850 vs 1000 -> diff 150 / 1000 = 15% (inclusive) -> detected
		atBound := [][]*types.Log{
			{pancakeV4Log(p4, big.NewInt(-425), big.NewInt(850))},
			{pancakeV4Log(p4, big.NewInt(-100), big.NewInt(200))},
			{pancakeV4Log(p4, big.NewInt(500), big.NewInt(-1000))},
		}
		if err := DetectSandwichForBundle(atBound); err == nil {
			t.Fatal("15% boundary mismatch must be detected")
		}
		// token1: 849 vs 1000 -> diff 151 / 1000 = 15.1% (> 15%) -> not flagged
		overBound := [][]*types.Log{
			{pancakeV4Log(p4, big.NewInt(-425), big.NewInt(849))},
			{pancakeV4Log(p4, big.NewInt(-100), big.NewInt(200))},
			{pancakeV4Log(p4, big.NewInt(500), big.NewInt(-1000))},
		}
		if err := DetectSandwichForBundle(overBound); err != nil {
			t.Fatalf("15.1%% mismatch must not be flagged, got: %v", err)
		}
	})

	t.Run("empty-short-and-zero-amount-inputs", func(t *testing.T) {
		p4 := common.HexToHash("0x8008000000000000000000000000000000000008000000000000000000000000")
		if err := DetectSandwichForBundle(nil); err != nil {
			t.Fatalf("nil bundle returned err: %v", err)
		}
		if err := DetectSandwichForBundle([][]*types.Log{{}, {}, {}}); err != nil {
			t.Fatalf("empty tx logs returned err: %v", err)
		}
		zeroBundle := [][]*types.Log{
			{pancakeV4Log(p4, big.NewInt(0), big.NewInt(0))},
			{pancakeV4Log(p4, big.NewInt(0), big.NewInt(0))},
			{pancakeV4Log(p4, big.NewInt(0), big.NewInt(0))},
		}
		if err := DetectSandwichForBundle(zeroBundle); err != nil {
			t.Fatalf("zero-amount swaps must not be flagged, got: %v", err)
		}
	})

	t.Run("withinTol-nil-nonpositive-and-immutability", func(t *testing.T) {
		x := new(big.Int).Lsh(big.NewInt(1), 300)
		y := new(big.Int).Sub(x, big.NewInt(1))
		xOrig := new(big.Int).Set(x)
		yOrig := new(big.Int).Set(y)

		if !withinTol(x, y) {
			t.Fatal("2^300 and 2^300-1 must be within tolerance")
		}
		if x.Cmp(xOrig) != 0 || y.Cmp(yOrig) != 0 {
			t.Fatal("withinTol must not mutate its arguments")
		}
		if withinTol(nil, x) || withinTol(x, nil) || withinTol(nil, nil) {
			t.Fatal("withinTol must return false for nil inputs")
		}
		if withinTol(big.NewInt(0), big.NewInt(0)) || withinTol(big.NewInt(-100), big.NewInt(-100)) || withinTol(big.NewInt(-100), big.NewInt(100)) {
			t.Fatal("withinTol must return false for non-positive inputs")
		}
	})

	t.Run("conserves-nil-bigints-safe", func(t *testing.T) {
		legs := []swapLeg{
			{dirs: swapDirections{token0To1: true}, reliable: true},
			{dirs: swapDirections{token0To1: true}, reliable: true},
			{dirs: swapDirections{token1To0: true}, reliable: true},
		}
		if isSandwich(legs) {
			t.Fatal("reliable legs with nil net deltas must not panic or match")
		}
	})
}

// 6. Concurrency safety under -race when multiple goroutines share bundle logs.
func TestDetectSandwichForBundle_ConcurrentRaceFree(t *testing.T) {
	pool := common.HexToHash("0x9009000000000000000000000000000000000009000000000000000000000000")
	dustSandwich := [][]*types.Log{
		{pancakeV4Log(pool, big.NewInt(-500), big.NewInt(1000)), pancakeV4Log(pool, big.NewInt(1), big.NewInt(-2)), pancakeV4Log(pool, big.NewInt(1), big.NewInt(-2))},
		{pancakeV4Log(pool, big.NewInt(-200), big.NewInt(400))},
		{pancakeV4Log(pool, big.NewInt(510), big.NewInt(-1000)), pancakeV4Log(pool, big.NewInt(-1), big.NewInt(2))},
	}
	cleanArb := [][]*types.Log{
		{pancakeV4Log(pool, big.NewInt(-50), big.NewInt(100))},
		{pancakeV4Log(pool, big.NewInt(-40), big.NewInt(80))},
		{pancakeV4Log(pool, big.NewInt(-50), big.NewInt(100)), pancakeV4Log(pool, big.NewInt(49), big.NewInt(-100))},
	}

	done := make(chan error, 32)
	for i := 0; i < 16; i++ {
		go func() {
			if err := DetectSandwichForBundle(dustSandwich); err == nil {
				done <- &testErr{"expected dustSandwich detection"}
				return
			}
			done <- nil
		}()
		go func() {
			if err := DetectSandwichForBundle(cleanArb); err != nil {
				done <- err
				return
			}
			done <- nil
		}()
	}
	for i := 0; i < 32; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}

type testErr struct{ msg string }

func (e *testErr) Error() string { return e.msg }

// --- Regression: P1-1 one-sided zero-amount & same-sign anomalous events ---

const (
	v2SwapSig = "0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822"
	v4SwapSig = "0x40e9cecb9f5f1f1c5b9c97dec2917b7ee92e57ba5563708daca94dd84ad7112f"
	p4SwapSig = "0x04206ad2b7c0f463bff3dd4f33c5735b0f2957a351e4f79763a4fa9e775dd237"
	dodoSig   = "0xc2c0245e056d5fb095f04cd6373bc770802ebd1e6c918eb78fdef843cdb37b0f"
)

// v2SwapLog builds a valid Uniswap V2 Swap log (3 topics, 128-byte data).
func v2SwapLog(pool common.Address, a0In, a1In, a0Out, a1Out int64) *types.Log {
	data := make([]byte, 128)
	big.NewInt(a0In).FillBytes(data[0:32])
	big.NewInt(a1In).FillBytes(data[32:64])
	big.NewInt(a0Out).FillBytes(data[64:96])
	big.NewInt(a1Out).FillBytes(data[96:128])
	return &types.Log{
		Address: pool,
		Topics: []common.Hash{
			common.HexToHash(v2SwapSig),
			common.HexToHash("0x0000000000000000000000001111111111111111111111111111111111111111"),
			common.HexToHash("0x0000000000000000000000002222222222222222222222222222222222222222"),
		},
		Data: data,
	}
}

// uniswapV4Log builds a valid Uniswap V4 Swap log (3 topics, 192-byte data;
// trader-perspective: amount0<0, amount1>0 => token0->token1).
func uniswapV4Log(poolID common.Hash, amount0, amount1 *big.Int) *types.Log {
	data := make([]byte, 192)
	copy(data[0:32], signed256(amount0))
	copy(data[32:64], signed256(amount1))
	return &types.Log{
		Topics: []common.Hash{
			common.HexToHash(v4SwapSig),
			poolID,
			common.HexToHash("0x0000000000000000000000005f5e8660d388db53a57b0650ab1565d95a21297f"),
		},
		Data: data,
	}
}

// Covers all 8 anomalous single-sided zero-amount and same-sign counterexamples across
// PancakeSwap V4, Uniswap V4, Uniswap V3, and Uniswap V2: none may fabricate counterparty
// amounts, stitch two one-sided logs into a bilateral leg, or downgrade to direction-only.
func TestDetectSandwichForBundle_AnomalousOneSidedAndSameSignNotFlagged(t *testing.T) {
	p4Pool := common.HexToHash("0x1234000000000000000000000000000000000000000000000000000000000000")
	v4Pool := common.HexToHash("0x5678000000000000000000000000000000000000000000000000000000000000")
	v3Pool := common.HexToAddress("0x0000000000000000000000000000000000001234")
	v2Pool := common.HexToAddress("0x0000000000000000000000000000000000005678")

	p4 := func(a, b int64) *types.Log { return pancakeV4Log(p4Pool, big.NewInt(a), big.NewInt(b)) }
	v4 := func(a, b int64) *types.Log { return uniswapV4Log(v4Pool, big.NewInt(a), big.NewInt(b)) }
	v3 := func(a, b int64) *types.Log { return v3SwapLog(v3Pool, a, b) }
	v2 := func(a0In, a1In, a0Out, a1Out int64) *types.Log { return v2SwapLog(v2Pool, a0In, a1In, a0Out, a1Out) }

	cases := []struct {
		name   string
		bundle [][]*types.Log
	}{
		{
			name: "pancakev4-tie-one-sided-back",
			bundle: [][]*types.Log{
				{p4(50, -100)}, {p4(20, -40)}, {p4(0, 100), p4(1, 0)},
			},
		},
		{
			name: "pancakev4-tie-one-sided-front",
			bundle: [][]*types.Log{
				{p4(0, 100), p4(1, 0)}, {p4(-40, 80)}, {p4(99, -200)},
			},
		},
		{
			name: "uniswapv4-tie-one-sided-back",
			bundle: [][]*types.Log{
				{v4(50, -100)}, {v4(20, -40)}, {v4(0, 100), v4(1, 0)},
			},
		},
		{
			name: "uniswapv3-same-sign-anomalous",
			bundle: [][]*types.Log{
				{v3(100, 50), v3(-1, 2)}, {v3(20, -40)}, {v3(-24, 48)},
			},
		},
		{
			name: "pancakev4-single-zero-amount",
			bundle: [][]*types.Log{
				{p4(50, -100)}, {p4(20, -40)}, {p4(0, 100)},
			},
		},
		{
			name: "uniswapv2-one-sided-net",
			bundle: [][]*types.Log{
				{v2(50, 0, 0, 100)}, {v2(20, 0, 0, 40)}, {v2(80, 100, 80, 0)},
			},
		},
		{
			name: "uniswapv3-two-one-sided-not-stitched",
			bundle: [][]*types.Log{
				{v3(50, -100)}, {v3(20, -40)}, {v3(0, 100), v3(-50, 0)},
			},
		},
		{
			name: "uniswapv3-single-one-sided",
			bundle: [][]*types.Log{
				{v3(50, -100)}, {v3(20, -40)}, {v3(0, 100)},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := DetectSandwichForBundle(c.bundle); err != nil {
				t.Fatalf("%s: anomalous event must not fabricate a sandwich, got: %v", c.name, err)
			}
		})
	}
}

// Anomalous one-sided or same-sign noise logs injected alongside a genuine sandwich
// must NOT hide the sandwich or downgrade the pool.
func TestDetectSandwichForBundle_AnomalousNoiseCannotHideRealSandwich(t *testing.T) {
	p4Pool := common.HexToHash("0xabcd000000000000000000000000000000000000000000000000000000000000")
	v2Pool := common.HexToAddress("0x000000000000000000000000000000000000abcd")
	v4Pool := common.HexToHash("0xef01000000000000000000000000000000000000000000000000000000000000")

	t.Run("pancakev4-sandwich-with-one-sided-noise", func(t *testing.T) {
		bundle := [][]*types.Log{
			{pancakeV4Log(p4Pool, big.NewInt(-500), big.NewInt(1000)), pancakeV4Log(p4Pool, big.NewInt(0), big.NewInt(1))},
			{pancakeV4Log(p4Pool, big.NewInt(-200), big.NewInt(400))},
			{pancakeV4Log(p4Pool, big.NewInt(510), big.NewInt(-1000)), pancakeV4Log(p4Pool, big.NewInt(100), big.NewInt(50))},
		}
		if err := DetectSandwichForBundle(bundle); err == nil {
			t.Fatal("genuine sandwich padded with anomalous logs must still be detected")
		}
	})

	t.Run("uniswapv2-dust-sandwich-detected", func(t *testing.T) {
		bundle := [][]*types.Log{
			{v2SwapLog(v2Pool, 500, 0, 0, 1000), v2SwapLog(v2Pool, 0, 2, 1, 0), v2SwapLog(v2Pool, 0, 2, 1, 0)},
			{v2SwapLog(v2Pool, 200, 0, 0, 400)},
			{v2SwapLog(v2Pool, 0, 1000, 510, 0), v2SwapLog(v2Pool, 1, 0, 0, 2)},
		}
		if err := DetectSandwichForBundle(bundle); err == nil {
			t.Fatal("Uniswap V2 mixed-direction dust sandwich must be detected")
		}
	})

	t.Run("uniswapv4-dust-sandwich-detected", func(t *testing.T) {
		bundle := [][]*types.Log{
			{uniswapV4Log(v4Pool, big.NewInt(-500), big.NewInt(1000)), uniswapV4Log(v4Pool, big.NewInt(1), big.NewInt(-2)), uniswapV4Log(v4Pool, big.NewInt(1), big.NewInt(-2))},
			{uniswapV4Log(v4Pool, big.NewInt(-200), big.NewInt(400))},
			{uniswapV4Log(v4Pool, big.NewInt(510), big.NewInt(-1000)), uniswapV4Log(v4Pool, big.NewInt(-1), big.NewInt(2))},
		}
		if err := DetectSandwichForBundle(bundle); err == nil {
			t.Fatal("Uniswap V4 mixed-direction dust sandwich must be detected")
		}
	})
}

// --- Regression: P1-2 nil logs and typed-nil parser outputs must never panic ---

func TestDetectSandwichForBundle_NilAndMalformedLogsSafe(t *testing.T) {
	malformedLogs := []*types.Log{
		nil,
		{}, // empty topics
		// Truncated Data=nil / short Data (with valid topic counts) for all 6 protocols
		{Topics: []common.Hash{common.HexToHash(v2SwapSig), common.Hash{}, common.Hash{}}, Data: nil},
		{Topics: []common.Hash{common.HexToHash(v2SwapSig), common.Hash{}, common.Hash{}}, Data: make([]byte, 64)},
		{Topics: []common.Hash{common.HexToHash(v3SwapSig), common.Hash{}, common.Hash{}}, Data: nil},
		{Topics: []common.Hash{common.HexToHash(v3SwapSig), common.Hash{}, common.Hash{}}, Data: make([]byte, 64)},
		{Topics: []common.Hash{common.HexToHash(v4SwapSig), common.Hash{}, common.Hash{}}, Data: nil},
		{Topics: []common.Hash{common.HexToHash(v4SwapSig), common.Hash{}, common.Hash{}}, Data: make([]byte, 191)},
		{Topics: []common.Hash{common.HexToHash(p4SwapSig), common.Hash{}, common.Hash{}}, Data: nil},
		{Topics: []common.Hash{common.HexToHash(p4SwapSig), common.Hash{}, common.Hash{}}, Data: make([]byte, 100)},
		{Topics: []common.Hash{common.HexToHash(dodoSig)}, Data: nil},
		{Topics: []common.Hash{common.HexToHash(dodoSig)}, Data: make([]byte, 191)},
		{Topics: []common.Hash{common.HexToHash(fourMemeBuySig)}, Data: nil},
		{Topics: []common.Hash{common.HexToHash(fourMemeSellSig)}, Data: make([]byte, 255)},
		// Wrong topic counts (with valid full Data) for all 6 protocols
		{Topics: []common.Hash{common.HexToHash(v2SwapSig)}, Data: make([]byte, 128)},
		{Topics: []common.Hash{common.HexToHash(v2SwapSig), common.Hash{}, common.Hash{}, common.Hash{}}, Data: make([]byte, 128)},
		{Topics: []common.Hash{common.HexToHash(v3SwapSig)}, Data: make([]byte, 224)},
		{Topics: []common.Hash{common.HexToHash(v3SwapSig), common.Hash{}, common.Hash{}, common.Hash{}}, Data: make([]byte, 224)},
		{Topics: []common.Hash{common.HexToHash(v4SwapSig)}, Data: make([]byte, 192)},
		{Topics: []common.Hash{common.HexToHash(p4SwapSig), common.Hash{}}, Data: make([]byte, 224)},
		{Topics: []common.Hash{common.HexToHash(dodoSig), common.Hash{}}, Data: make([]byte, 192)},
		{Topics: []common.Hash{common.HexToHash(fourMemeBuySig), common.Hash{}}, Data: make([]byte, 256)},
	}

	t.Run("parse-swap-events-skips-all-nil-and-malformed", func(t *testing.T) {
		if got := protocols.ParseSwapEvents(malformedLogs); len(got) != 0 {
			t.Fatalf("expected 0 parsed swaps from malformed logs, got %d", len(got))
		}
	})

	t.Run("nil-log-element-in-bundle", func(t *testing.T) {
		if err := DetectSandwichForBundle([][]*types.Log{{nil}, {}, {}}); err != nil {
			t.Fatalf("nil log element must not panic or flag, got: %v", err)
		}
	})

	t.Run("truncated-v3-nil-data-in-bundle", func(t *testing.T) {
		l := v3SwapLog(common.Address{}, 1, -1)
		l.Data = nil
		if err := DetectSandwichForBundle([][]*types.Log{{l}, {}, {}}); err != nil {
			t.Fatalf("truncated V3 log must not panic or flag, got: %v", err)
		}
	})

	t.Run("all-malformed-logs-no-panic-no-fabricated-leg", func(t *testing.T) {
		bundle := [][]*types.Log{malformedLogs, malformedLogs, malformedLogs}
		if err := DetectSandwichForBundle(bundle); err != nil {
			t.Fatalf("malformed logs must not fabricate a sandwich, got: %v", err)
		}
	})

	t.Run("malformed-logs-interleaved-with-real-sandwich-still-detected", func(t *testing.T) {
		pool := common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD")
		tx1 := append([]*types.Log{nil, malformedLogs[4]}, v3SwapLog(pool, 500, -1000))
		tx2 := append([]*types.Log{nil, malformedLogs[8]}, v3SwapLog(pool, 200, -400))
		tx3 := append([]*types.Log{malformedLogs[2], malformedLogs[14]}, v3SwapLog(pool, -510, 1000))
		if err := DetectSandwichForBundle([][]*types.Log{tx1, tx2, tx3}); err == nil {
			t.Fatal("real sandwich interleaved with nil/malformed logs must still be detected")
		}
	})

	t.Run("malformed-logs-interleaved-with-clean-bundle-not-flagged", func(t *testing.T) {
		pool := common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD")
		tx1 := append([]*types.Log{nil, malformedLogs[4]}, v3SwapLog(pool, 50, -100))
		tx2 := append([]*types.Log{nil, malformedLogs[8]}, v3SwapLog(pool, 100, -200))
		tx3 := append([]*types.Log{malformedLogs[2], malformedLogs[14]}, v3SwapLog(pool, -120, 240))
		if err := DetectSandwichForBundle([][]*types.Log{tx1, tx2, tx3}); err != nil {
			t.Fatalf("non-conserving bundle with malformed logs must not be flagged, got: %v", err)
		}
	})
}

// --- Regression: R2-P1-1 Uniswap V4 & PancakeSwap V4 trader-perspective sign convention ---

func TestV4SignConventionAndAsymmetricConservation(t *testing.T) {
	v4Pool := common.HexToHash("0xa1a2000000000000000000000000000000000000000000000000000000000000")
	p4Pool := common.HexToHash("0xb1b2000000000000000000000000000000000000000000000000000000000000")

	type v4Proto struct {
		name   string
		poolID common.Hash
		build  func(a0, a1 int64) *types.Log
	}
	protos := []v4Proto{
		{
			name:   "uniswapv4",
			poolID: v4Pool,
			build:  func(a0, a1 int64) *types.Log { return uniswapV4Log(v4Pool, big.NewInt(a0), big.NewInt(a1)) },
		},
		{
			name:   "pancakev4",
			poolID: p4Pool,
			build:  func(a0, a1 int64) *types.Log { return pancakeV4Log(p4Pool, big.NewInt(a0), big.NewInt(a1)) },
		},
	}

	for _, pr := range protos {
		pairAddr := common.BytesToAddress(pr.poolID[:20])

		t.Run(pr.name+"/adapter-and-leg-exact-deltas-both-directions", func(t *testing.T) {
			// token0 -> token1: trader pays 500 token0 (amount0=-500), receives 1000 token1 (amount1=+1000).
			log0To1 := pr.build(-500, 1000)
			swaps := protocols.ParseSwapEvents([]*types.Log{log0To1})
			if len(swaps) != 1 {
				t.Fatalf("expected 1 swap, got %d", len(swaps))
			}
			s := swaps[0]
			if !s.IsToken0To1() {
				t.Fatal("(-500,+1000) must have IsToken0To1()==true")
			}
			if s.AmountIn().Cmp(big.NewInt(500)) != 0 || s.AmountOut().Cmp(big.NewInt(1000)) != 0 {
				t.Fatalf("(-500,+1000) expected AmountIn=500 AmountOut=1000, got %v / %v", s.AmountIn(), s.AmountOut())
			}
			dp, ok := s.(protocols.TokenDeltaProvider)
			if !ok {
				t.Fatal("expected TokenDeltaProvider")
			}
			d0, d1 := dp.TraderTokenDeltas()
			if d0.Cmp(big.NewInt(-500)) != 0 || d1.Cmp(big.NewInt(1000)) != 0 {
				t.Fatalf("expected TraderTokenDeltas=(-500,+1000), got (%v,%v)", d0, d1)
			}
			// Returned copies must be independent.
			d0.SetInt64(999999)
			d1.SetInt64(-999999)
			d0b, d1b := dp.TraderTokenDeltas()
			if d0b.Cmp(big.NewInt(-500)) != 0 || d1b.Cmp(big.NewInt(1000)) != 0 {
				t.Fatalf("mutating returned deltas must not affect adapter state, got (%v,%v)", d0b, d1b)
			}
			legs := legsPerPool([]*types.Log{log0To1})
			leg, exists := legs[pairAddr]
			if !exists || !leg.reliable || !leg.dirs.token0To1 || leg.dirs.token1To0 ||
				leg.dT0.Cmp(big.NewInt(-500)) != 0 || leg.dT1.Cmp(big.NewInt(1000)) != 0 {
				t.Fatalf("unexpected leg for (-500,+1000): %+v", leg)
			}

			// token1 -> token0: trader receives 600 token0 (amount0=+600), pays 1000 token1 (amount1=-1000).
			log1To0 := pr.build(600, -1000)
			swaps = protocols.ParseSwapEvents([]*types.Log{log1To0})
			if len(swaps) != 1 {
				t.Fatalf("expected 1 swap, got %d", len(swaps))
			}
			s = swaps[0]
			if s.IsToken0To1() {
				t.Fatal("(+600,-1000) must have IsToken0To1()==false")
			}
			if s.AmountIn().Cmp(big.NewInt(1000)) != 0 || s.AmountOut().Cmp(big.NewInt(600)) != 0 {
				t.Fatalf("(+600,-1000) expected AmountIn=1000 AmountOut=600, got %v / %v", s.AmountIn(), s.AmountOut())
			}
			d0, d1 = s.(protocols.TokenDeltaProvider).TraderTokenDeltas()
			if d0.Cmp(big.NewInt(600)) != 0 || d1.Cmp(big.NewInt(-1000)) != 0 {
				t.Fatalf("expected TraderTokenDeltas=(+600,-1000), got (%v,%v)", d0, d1)
			}
			legs = legsPerPool([]*types.Log{log1To0})
			leg, exists = legs[pairAddr]
			if !exists || !leg.reliable || leg.dirs.token0To1 || !leg.dirs.token1To0 ||
				leg.dT0.Cmp(big.NewInt(600)) != 0 || leg.dT1.Cmp(big.NewInt(-1000)) != 0 {
				t.Fatalf("unexpected leg for (+600,-1000): %+v", leg)
			}
		})

		t.Run(pr.name+"/asymmetric-bbs-conserving-detected", func(t *testing.T) {
			// Asset token1: 1000 vs 1000 (0% mismatch -> must detect); quote token0: 500 vs 600 (16.67%).
			bundle := [][]*types.Log{
				{pr.build(-500, 1000)},
				{pr.build(-200, 320)},
				{pr.build(600, -1000)},
			}
			if err := DetectSandwichForBundle(bundle); err == nil {
				t.Fatalf("%s: asymmetric conserving BBS sandwich must be detected", pr.name)
			}
		})

		t.Run(pr.name+"/asymmetric-bbs-non-conserving-not-flagged", func(t *testing.T) {
			// Asset token1: 1000 vs 800 (20% mismatch > 15% -> must pass); quote token0: 500 vs 510 (1.96%).
			bundle := [][]*types.Log{
				{pr.build(-500, 1000)},
				{pr.build(-200, 320)},
				{pr.build(510, -800)},
			}
			if err := DetectSandwichForBundle(bundle); err != nil {
				t.Fatalf("%s: asymmetric non-conserving BBS bundle must not be flagged, got: %v", pr.name, err)
			}
		})

		t.Run(pr.name+"/asymmetric-ssb-conserving-detected", func(t *testing.T) {
			// Reverse orientation (asset token0): 1000 vs 1000 (0% -> must detect); quote token1: 500 vs 600 (16.67%).
			bundle := [][]*types.Log{
				{pr.build(1000, -500)},
				{pr.build(320, -200)},
				{pr.build(-1000, 600)},
			}
			if err := DetectSandwichForBundle(bundle); err == nil {
				t.Fatalf("%s: asymmetric conserving SSB sandwich must be detected", pr.name)
			}
		})

		t.Run(pr.name+"/asymmetric-ssb-non-conserving-not-flagged", func(t *testing.T) {
			// Reverse orientation (asset token0): 1000 vs 800 (20% > 15% -> must pass); quote token1: 500 vs 510 (1.96%).
			bundle := [][]*types.Log{
				{pr.build(1000, -500)},
				{pr.build(320, -200)},
				{pr.build(-800, 510)},
			}
			if err := DetectSandwichForBundle(bundle); err != nil {
				t.Fatalf("%s: asymmetric non-conserving SSB bundle must not be flagged, got: %v", pr.name, err)
			}
		})
	}

	t.Run("testCase7PancakeV4-conserves-exact-token1-asset", func(t *testing.T) {
		p7Addr := common.BytesToAddress(common.HexToHash("0x9a5d9822856a5b78491108a85725d4488352ccd5dcff2f8dbcd0a5a4b5edb3be").Bytes()[:20])
		front := legsPerPool(testCase7PancakeV4[0])[p7Addr]
		victim := legsPerPool(testCase7PancakeV4[1])[p7Addr]
		back := legsPerPool(testCase7PancakeV4[2])[p7Addr]
		if !front.dirs.token0To1 || !victim.dirs.token0To1 || !back.dirs.token1To0 {
			t.Fatalf("unexpected testCase7PancakeV4 directions: front=%+v victim=%+v back=%+v", front.dirs, victim.dirs, back.dirs)
		}
		// Front acquired token1 (dT1>0) and back disposed virtually identical token1 (diff = 1 wei).
		diff := new(big.Int).Add(front.dT1, back.dT1)
		if diff.Cmp(big.NewInt(1)) != 0 {
			t.Fatalf("expected 1 wei token1 residual in testCase7PancakeV4, got %v", diff)
		}
	})

	t.Run("uniswapv3-pool-perspective-negation-preserved", func(t *testing.T) {
		v3Pool := common.HexToAddress("0x194fb07E51EEb6FeC9Eae4edad6523F8dFF2C7eD")
		// Pool-perspective (+500,-1000) -> trader pays 500 token0, receives 1000 token1 (-500,+1000).
		leg := legsPerPool([]*types.Log{v3SwapLog(v3Pool, 500, -1000)})[v3Pool]
		if !leg.reliable || !leg.dirs.token0To1 || leg.dirs.token1To0 ||
			leg.dT0.Cmp(big.NewInt(-500)) != 0 || leg.dT1.Cmp(big.NewInt(1000)) != 0 {
			t.Fatalf("unexpected V3 leg: %+v", leg)
		}
	})
}

// --- Regression: R2-P1-2 strict ABI topic count & data length validation ---

func TestDetectSandwichForBundle_StrictABITopicCountAndDataLength(t *testing.T) {
	const (
		uniV3SwapSig   = "0xc42079f94a6350d7e6235f29174924f928cc2ac818eb64fed8004e115fbcca67"
		v2FeeSwapSig   = "0x606ecd02b3e3b4778f8e97b2e03351de14224efaa5fa64e62200afc9395c2499"
		algebraSwapSig = "0x121cb44ee54098b1a04743c487e7460d8dd429b27f88b1f4d4767396e1a59f79"
	)
	t1 := common.HexToHash("0x0000000000000000000000001111111111111111111111111111111111111111")
	t2 := common.HexToHash("0x0000000000000000000000002222222222222222222222222222222222222222")
	t3 := common.HexToHash("0x0000000000000000000000003333333333333333333333333333333333333333")

	makeTopics := func(sig string, count int) []common.Hash {
		all := []common.Hash{common.HexToHash(sig), t1, t2, t3}
		return all[:count]
	}

	// 1. V2 back-run with 1, 2, or 4 topics (full 128B data) -> rejected (3 cases)
	v2Pool := common.HexToAddress("0x000000000000000000000000000000000000aa02")
	for _, nTopics := range []int{1, 2, 4} {
		nTopics := nTopics
		t.Run("v2-invalid-topic-count-"+string(rune('0'+nTopics)), func(t *testing.T) {
			badBack := v2SwapLog(v2Pool, 0, 100, 50, 0)
			badBack.Topics = makeTopics(v2SwapSig, nTopics)
			if got := protocols.ParseSwapEvents([]*types.Log{badBack}); len(got) != 0 {
				t.Fatalf("V2 with %d topics must return nil, got %d swaps", nTopics, len(got))
			}
			if legs := legsPerPool([]*types.Log{badBack}); len(legs) != 0 {
				t.Fatalf("V2 with %d topics must not create legs, got %+v", nTopics, legs)
			}
			bundle := [][]*types.Log{
				{v2SwapLog(v2Pool, 50, 0, 0, 100)},
				{v2SwapLog(v2Pool, 20, 0, 0, 40)},
				{badBack},
			}
			if err := DetectSandwichForBundle(bundle); err != nil {
				t.Fatalf("V2 bad back-run (%d topics) must not be flagged, got: %v", nTopics, err)
			}
		})
	}

	// 2. Standard Uniswap V3 (160B) & PancakeV3 (224B) back-run with 1, 2, or 4 topics -> rejected (6 cases)
	v3Pool := common.HexToAddress("0x000000000000000000000000000000000000aa03")
	uniV3Log := func(a0, a1 int64) *types.Log {
		data := make([]byte, 160)
		copy(data[0:32], int256Bytes(a0))
		copy(data[32:64], int256Bytes(a1))
		return &types.Log{Address: v3Pool, Topics: makeTopics(uniV3SwapSig, 3), Data: data}
	}
	for _, nTopics := range []int{1, 2, 4} {
		nTopics := nTopics
		t.Run("univ3-invalid-topic-count-"+string(rune('0'+nTopics)), func(t *testing.T) {
			badBack := uniV3Log(-50, 100)
			badBack.Topics = makeTopics(uniV3SwapSig, nTopics)
			if got := protocols.ParseSwapEvents([]*types.Log{badBack}); len(got) != 0 {
				t.Fatalf("UniV3 with %d topics must return nil, got %d swaps", nTopics, len(got))
			}
			bundle := [][]*types.Log{
				{uniV3Log(50, -100)},
				{uniV3Log(20, -40)},
				{badBack},
			}
			if err := DetectSandwichForBundle(bundle); err != nil {
				t.Fatalf("UniV3 bad back-run (%d topics) must not be flagged, got: %v", nTopics, err)
			}
		})
		t.Run("pancakev3-invalid-topic-count-"+string(rune('0'+nTopics)), func(t *testing.T) {
			badBack := v3SwapLog(v3Pool, -50, 100)
			badBack.Topics = makeTopics(v3SwapSig, nTopics)
			if got := protocols.ParseSwapEvents([]*types.Log{badBack}); len(got) != 0 {
				t.Fatalf("PancakeV3 with %d topics must return nil, got %d swaps", nTopics, len(got))
			}
			bundle := [][]*types.Log{
				{v3SwapLog(v3Pool, 50, -100)},
				{v3SwapLog(v3Pool, 20, -40)},
				{badBack},
			}
			if err := DetectSandwichForBundle(bundle); err != nil {
				t.Fatalf("PancakeV3 bad back-run (%d topics) must not be flagged, got: %v", nTopics, err)
			}
		})
	}

	// 3. Uniswap V4 back-run with 3 topics and truncated Data (64, 128, 191 bytes) -> rejected (3 cases)
	v4Pool := common.HexToHash("0xaa04000000000000000000000000000000000000000000000000000000000000")
	for _, truncLen := range []int{64, 128, 191} {
		truncLen := truncLen
		name := "uniswapv4-truncated-data-" + big.NewInt(int64(truncLen)).String()
		t.Run(name, func(t *testing.T) {
			badBack := uniswapV4Log(v4Pool, big.NewInt(50), big.NewInt(-100))
			badBack.Data = badBack.Data[:truncLen]
			if got := protocols.ParseSwapEvents([]*types.Log{badBack}); len(got) != 0 {
				t.Fatalf("UniV4 with %d-byte data must return nil, got %d swaps", truncLen, len(got))
			}
			if legs := legsPerPool([]*types.Log{badBack}); len(legs) != 0 {
				t.Fatalf("UniV4 with %d-byte data must not create legs, got %+v", truncLen, legs)
			}
			bundle := [][]*types.Log{
				{uniswapV4Log(v4Pool, big.NewInt(-50), big.NewInt(100))},
				{uniswapV4Log(v4Pool, big.NewInt(-20), big.NewInt(40))},
				{badBack},
			}
			if err := DetectSandwichForBundle(bundle); err != nil {
				t.Fatalf("UniV4 truncated back-run (%dB) must not be flagged, got: %v", truncLen, err)
			}
		})
	}

	// 4. Variant ABI minimum data lengths (V2 fee 160B, PancakeV3 224B, Algebra 224B)
	t.Run("variant-abi-min-data-lengths", func(t *testing.T) {
		shortV2Fee := &types.Log{Address: v2Pool, Topics: makeTopics(v2FeeSwapSig, 3), Data: make([]byte, 128)}
		fullV2Fee := &types.Log{Address: v2Pool, Topics: makeTopics(v2FeeSwapSig, 3), Data: make([]byte, 160)}
		shortP3 := &types.Log{Address: v3Pool, Topics: makeTopics(v3SwapSig, 3), Data: make([]byte, 160)}
		shortAlg := &types.Log{Address: v3Pool, Topics: makeTopics(algebraSwapSig, 3), Data: make([]byte, 160)}
		fullAlg := &types.Log{Address: v3Pool, Topics: makeTopics(algebraSwapSig, 3), Data: make([]byte, 224)}
		if got := protocols.ParseSwapEvents([]*types.Log{shortV2Fee, shortP3, shortAlg}); len(got) != 0 {
			t.Fatalf("truncated variant logs must not parse, got %d", len(got))
		}
		if got := protocols.ParseSwapEvents([]*types.Log{fullV2Fee, fullAlg}); len(got) != 2 {
			t.Fatalf("full variant logs must parse, got %d", len(got))
		}
	})

	// 5. Interleaved malformed ABI logs do not break detection of valid full V2/V3/V4 sandwiches
	t.Run("interleaved-bad-abi-logs-with-valid-sandwich-still-detected", func(t *testing.T) {
		badV2 := v2SwapLog(v2Pool, 0, 100, 50, 0)
		badV2.Topics = makeTopics(v2SwapSig, 2)
		badV4 := uniswapV4Log(v4Pool, big.NewInt(50), big.NewInt(-100))
		badV4.Data = badV4.Data[:191]
		bundle := [][]*types.Log{
			{badV2, badV4, uniswapV4Log(v4Pool, big.NewInt(-500), big.NewInt(1000))},
			{badV2, uniswapV4Log(v4Pool, big.NewInt(-200), big.NewInt(320))},
			{badV4, uniswapV4Log(v4Pool, big.NewInt(600), big.NewInt(-1000))},
		}
		if err := DetectSandwichForBundle(bundle); err == nil {
			t.Fatal("valid Uniswap V4 sandwich interleaved with malformed V2/V4 logs must still be detected")
		}
	})
}

// --- Regression: R3-P1-1 DODO (192B) & FourMeme (256B) full ABI data length validation ---

func TestDetectSandwichForBundle_DodoAndFourMemeStrictDataLength(t *testing.T) {
	addrA := common.HexToAddress("0x0100000000000000000000000000000000000001")
	addrB := common.HexToAddress("0x0200000000000000000000000000000000000002")
	fmToken := common.HexToAddress("0x000000000000000000000000000000000000bEEF")

	truncate := func(orig *types.Log, n int) *types.Log {
		cpy := *orig
		cpy.Data = append([]byte(nil), orig.Data[:n]...)
		return &cpy
	}

	type dirCase struct {
		name      string
		fwd       func() *types.Log
		rev       func() *types.Log
		wantFwd01 bool
		shortLens []int
	}
	cases := []dirCase{
		{
			name:      "dodo-bbs",
			fwd:       func() *types.Log { return dodoSwapLog(addrA, addrB, 100, 50) },
			rev:       func() *types.Log { return dodoSwapLog(addrB, addrA, 50, 100) },
			wantFwd01: true,
			shortLens: []int{128, 191},
		},
		{
			name:      "dodo-ssb",
			fwd:       func() *types.Log { return dodoSwapLog(addrB, addrA, 100, 50) },
			rev:       func() *types.Log { return dodoSwapLog(addrA, addrB, 50, 100) },
			wantFwd01: false,
			shortLens: []int{128, 191},
		},
		{
			name:      "fourmeme-purchase-then-truncated-sale",
			fwd:       func() *types.Log { return fourMemeSwapLog(fmToken, true) },
			rev:       func() *types.Log { return fourMemeSwapLog(fmToken, false) },
			wantFwd01: true,
			shortLens: []int{32, 255},
		},
		{
			name:      "fourmeme-sale-then-truncated-purchase",
			fwd:       func() *types.Log { return fourMemeSwapLog(fmToken, false) },
			rev:       func() *types.Log { return fourMemeSwapLog(fmToken, true) },
			wantFwd01: false,
			shortLens: []int{32, 255},
		},
	}

	for _, tc := range cases {
		pairAddr := protocols.ParseSwapEvents([]*types.Log{tc.fwd()})[0].PairID()

		for _, n := range tc.shortLens {
			n := n
			sub := tc.name + "/trunc-" + big.NewInt(int64(n)).String()
			t.Run(sub, func(t *testing.T) {
				shortRev := truncate(tc.rev(), n)
				if got := protocols.ParseSwapEvents([]*types.Log{shortRev}); len(got) != 0 {
					t.Fatalf("truncated %dB log must return nil, got %d swaps", n, len(got))
				}
				if legs := legsPerPool([]*types.Log{shortRev}); len(legs) != 0 {
					t.Fatalf("truncated %dB log must create 0 legs, got %+v", n, legs)
				}
				// [T, T, F_short] -> must pass
				if err := DetectSandwichForBundle([][]*types.Log{{tc.fwd()}, {tc.fwd()}, {shortRev}}); err != nil {
					t.Fatalf("[T,T,F_short(%dB)] must not be flagged, got: %v", n, err)
				}
				// [T, T, T + F_short] -> same-tx valid forward + truncated reverse must keep only forward direction and pass
				mixedLegs := legsPerPool([]*types.Log{tc.fwd(), shortRev})
				leg := mixedLegs[pairAddr]
				if leg.dirs.token0To1 != tc.wantFwd01 || leg.dirs.token1To0 != !tc.wantFwd01 {
					t.Fatalf("truncated reverse log polluted direction bits: got %+v", leg.dirs)
				}
				if err := DetectSandwichForBundle([][]*types.Log{{tc.fwd()}, {tc.fwd()}, {tc.fwd(), shortRev}}); err != nil {
					t.Fatalf("[T,T,T+F_short(%dB)] must not be flagged, got: %v", n, err)
				}
				// [T, T, F_short + F_full] -> full valid reverse event still detected
				if err := DetectSandwichForBundle([][]*types.Log{{tc.fwd()}, {tc.fwd()}, {shortRev, tc.rev()}}); err == nil {
					t.Fatalf("[T,T,F_short(%dB)+F_full] must still be detected", n)
				}
			})
		}

		t.Run(tc.name+"/full-length-detected-and-all-fwd-passes", func(t *testing.T) {
			if err := DetectSandwichForBundle([][]*types.Log{{tc.fwd()}, {tc.fwd()}, {tc.fwd()}}); err != nil {
				t.Fatalf("[T,T,T] must not be flagged, got: %v", err)
			}
			if err := DetectSandwichForBundle([][]*types.Log{{tc.fwd()}, {tc.fwd()}, {tc.rev()}}); err == nil {
				t.Fatal("[T,T,F_full] must be detected")
			}
		})
	}
}
