// SPDX-License-Identifier: BUSL-1.1
pragma solidity ^0.8.24;

import "../src/FugetsuVault.sol";

interface Vm {
    function envUint(string calldata name) external view returns (uint256);
    function envAddress(string calldata name) external view returns (address);
    function startBroadcast(uint256 privateKey) external;
    function stopBroadcast() external;
}

contract DeployVault {
    Vm private constant vm = Vm(address(uint160(uint256(keccak256("hevm cheat code")))));

    function run() external returns (FugetsuVault vault) {
        uint256 deployerKey = vm.envUint("DEPLOYER_PRIVATE_KEY");
        address treasury = vm.envAddress("TREASURY_ADDRESS");
        address dexRouter = vm.envAddress("DEX_ROUTER_ADDRESS");

        vm.startBroadcast(deployerKey);
        vault = new FugetsuVault(treasury, dexRouter);
        vm.stopBroadcast();
    }
}
