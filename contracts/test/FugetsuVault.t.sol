// SPDX-License-Identifier: BUSL-1.1
pragma solidity ^0.8.24;

import {FugetsuVault} from "../src/FugetsuVault.sol";

interface Vm {
    function warp(uint256 newTimestamp) external;
    function deal(address account, uint256 newBalance) external;
    function prank(address msgSender) external;
}

contract MockStablecoin {
    mapping(address => uint256) public balanceOf;
    mapping(address => mapping(address => uint256)) public allowance;

    function mint(address to, uint256 amount) external {
        balanceOf[to] += amount;
    }

    function approve(address spender, uint256 amount) external returns (bool) {
        allowance[msg.sender][spender] = amount;
        return true;
    }

    function transferFrom(address from, address to, uint256 amount) external returns (bool) {
        require(balanceOf[from] >= amount, "INSUFFICIENT");
        allowance[from][msg.sender] -= amount;
        balanceOf[from] -= amount;
        balanceOf[to] += amount;
        return true;
    }
}

contract MockDexRouter {
    MockStablecoin public immutable token;

    constructor(MockStablecoin _token) {
        token = _token;
    }

    receive() external payable {}

    function swapExactTokensForETH(uint256 amountIn, uint256 ethOut) external {
        require(token.transferFrom(msg.sender, address(this), amountIn), "PULL_FAIL");
        (bool ok, ) = msg.sender.call{value: ethOut}("");
        require(ok, "ETH_SEND_FAIL");
    }
}

contract FugetsuVaultTest {
    Vm constant vm = Vm(address(uint160(uint256(keccak256("hevm cheat code")))));

    FugetsuVault internal vault;
    MockStablecoin internal usdc;
    MockDexRouter internal router;

    address internal treasury = address(0xC01D0001);
    address internal alice = address(0xA11CE001);
    address internal whale = address(0xB16B0551);

    function setUp() public {
        usdc = new MockStablecoin();
        router = new MockDexRouter(usdc);
        vault = new FugetsuVault(treasury, address(router));
        vm.deal(alice, 1_000 ether);
        vm.deal(whale, 10_000 ether);
        vm.deal(address(router), 5_000 ether);
    }

    function testAxiomA1ZeroPremineAndNavAnchor() public {
        require(vault.totalSupply() == 0, "A1: non-zero genesis supply");
        vm.prank(alice);
        uint256 shares = vault.depositNative{value: 100 ether}(alice, 0);
        require(shares == 99.7 ether, "A1: base fee mismatch");
        require(treasury.balance == 0.3 ether, "A3: treasury fee mismatch");
        require(vault.totalReserve() == 99.7 ether, "A1: reserve mismatch");
    }

    function testAxiomA4ZeroStaticStablecoinCustody() public {
        usdc.mint(alice, 2_000e6);
        vm.prank(alice);
        usdc.approve(address(vault), 2_000e6);

        bytes memory swapData = abi.encodeWithSelector(
            MockDexRouter.swapExactTokensForETH.selector,
            2_000e6,
            1 ether
        );

        vm.prank(alice);
        uint256 shares = vault.depositERC20Atomic(address(usdc), 2_000e6, 1 ether, 0, alice, swapData);
        require(shares > 0, "A4: mint failed");
        require(usdc.balanceOf(address(vault)) == 0, "A4: static stablecoin leaked in vault");
    }

    function testAxiomA5WhaleSplitResistanceAndTimeDecayExit() public {
        vm.prank(alice);
        vault.depositNative{value: 100 ether}(alice, 0);

        uint256 singleFeeBps = vault.previewEntryFeeBps(50 ether);
        require(singleFeeBps > 700, "A5: whale premium too low");

        vm.prank(whale);
        vault.depositNative{value: 25 ether}(whale, 0);
        uint256 secondSplitFeeBps = vault.previewEntryFeeBps(25 ether);
        require(secondSplitFeeBps > 500, "A5: 1h slope failed to penalize split");

        require(vault.previewExitFeeBps(alice) == 500, "A5: early exit fee not 5%");
        vm.warp(block.timestamp + 8 days);
        require(vault.previewExitFeeBps(alice) == 100, "A5: mid exit fee not 1%");
        vm.warp(block.timestamp + 83 days);
        require(vault.previewExitFeeBps(alice) == 20, "A5: mature exit fee not 0.2%");
    }

    function testFuzzDepositAndRedeemSolvency(uint96 rawAmount) public {
        uint256 amount = uint256(rawAmount);
        if (amount < 0.001 ether || amount > 500 ether) return;
        vm.deal(alice, amount);
        vm.prank(alice);
        uint256 shares = vault.depositNative{value: amount}(alice, 0);
        vm.warp(block.timestamp + 91 days);
        vm.prank(alice);
        uint256 out = vault.redeemNative(shares, alice, 0);
        require(out > 0 && vault.totalSupply() == 0, "Fuzz: solvency broken");
    }
}
