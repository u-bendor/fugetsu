// SPDX-License-Identifier: BUSL-1.1
pragma solidity ^0.8.24;

/// @title IFugetsuVault - Non-Custodial Bullion Vault & Atomic Privacy Router Interface
/// @notice Zero pre-mine, zero admin blacklist/pause, zero static stablecoin custody.
interface IFugetsuVault {
    event Deposited(
        address indexed recipient,
        uint256 netHardAssetIn,
        uint256 sharesMinted,
        uint256 protocolFeeOut
    );

    event Redeemed(
        address indexed sender,
        address indexed recipient,
        uint256 sharesBurned,
        uint256 netHardAssetOut,
        uint256 protocolFeeOut
    );

    event AtomicSwapDeposited(
        address indexed tokenIn,
        address indexed recipient,
        uint256 tokenAmountIn,
        uint256 netHardAssetIn,
        uint256 sharesMinted
    );

    error ZeroAmount();
    error ZeroAddress();
    error InsufficientOutput();
    error ReentrancyGuardLocked();
    error SwapExecutionFailed();
    error NativeTransferFailed();

    /// @notice Deposit native hard currency (ETH) and mint NAV-anchored FGT shares.
    function depositNative(address recipient, uint256 minSharesOut) external payable returns (uint256 shares);

    /// @notice Atomically swap centralized ERC20 (e.g., USDC/USDT) via DEX router into native hard currency in the same tx.
    /// @dev Enforces A4: contract never holds centralized stablecoins across transaction boundaries.
    function depositERC20Atomic(
        address tokenIn,
        uint256 amountIn,
        uint256 minHardAssetOut,
        uint256 minSharesOut,
        address recipient,
        bytes calldata swapCalldata
    ) external returns (uint256 shares);

    /// @notice Burn FGT shares and withdraw native hard currency after time-decay exit fee.
    function redeemNative(uint256 shares, address recipient, uint256 minHardAssetOut) external returns (uint256 netOut);

    /// @notice Calculate current entry fee in basis points (1e4 = 100%) based on 1h net inflow slope & reserve ratio.
    function previewEntryFeeBps(uint256 incomingHardAsset) external view returns (uint256 feeBps);

    /// @notice Calculate time-decay exit fee in basis points based on recipient's weighted lock timestamp.
    function previewExitFeeBps(address account) external view returns (uint256 feeBps);

    /// @notice Immutable offline cold-wallet treasury receiving native protocol fees.
    function treasury() external view returns (address);

    /// @notice Total native hard currency reserve locked in the vault.
    function totalReserve() external view returns (uint256);
}
