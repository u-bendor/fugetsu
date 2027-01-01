// SPDX-License-Identifier: BUSL-1.1
pragma solidity ^0.8.24;

import {IFugetsuVault} from "./IFugetsuVault.sol";

interface IERC20Minimal {
    function balanceOf(address account) external view returns (uint256);
    function transferFrom(address from, address to, uint256 value) external returns (bool);
    function approve(address spender, uint256 value) external returns (bool);
}

/// @title FugetsuVault - Thermodynamic Non-Custodial Bullion Vault & Privacy Router
/// @notice Pure passive state machine: 0 pre-mine, no owner/admin, no pause, no blacklist, zero static ERC20 custody.
contract FugetsuVault is IFugetsuVault {
    string public constant name = "Fugetsu Bullion Share";
    string public constant symbol = "FGT";
    uint8 public constant decimals = 18;

    uint256 public constant BPS_DENOMINATOR = 10_000;
    uint256 public constant BASE_ENTRY_FEE_BPS = 30;       // 0.30% base entry fee
    uint256 public constant MAX_ENTRY_FEE_BPS = 1_500;     // 15.00% cap under extreme congestion/whale split
    uint256 public constant EARLY_EXIT_FEE_BPS = 500;      // 5.00% exit fee within 7 days
    uint256 public constant STANDARD_EXIT_FEE_BPS = 100;   // 1.00% exit fee between 7 and 90 days
    uint256 public constant MATURE_EXIT_FEE_BPS = 20;      // 0.20% exit fee after 90 days
    uint256 public constant WINDOW_DURATION = 1 hours;

    address public immutable override treasury;
    address public immutable dexRouter;

    uint256 public totalSupply;
    mapping(address => uint256) public balanceOf;
    mapping(address => mapping(address => uint256)) public allowance;
    mapping(address => uint256) public weightedEntryTimestamp;

    uint256 public windowStartTimestamp;
    uint256 public windowNetInflow;
    uint256 private _lock = 1;

    modifier nonReentrant() {
        if (_lock != 1) revert ReentrancyGuardLocked();
        _lock = 2;
        _;
        _lock = 1;
    }

    constructor(address _treasury, address _dexRouter) {
        if (_treasury == address(0) || _dexRouter == address(0)) revert ZeroAddress();
        treasury = _treasury;
        dexRouter = _dexRouter;
        windowStartTimestamp = block.timestamp;
    }

    receive() external payable {
        if (msg.sender != dexRouter) {
            _depositNative(msg.sender, msg.value, 0);
        }
    }

    function totalReserve() public view override returns (uint256) {
        return address(this).balance;
    }

    function depositNative(address recipient, uint256 minSharesOut) external payable override nonReentrant returns (uint256 shares) {
        shares = _depositNative(recipient, msg.value, minSharesOut);
    }

    function depositERC20Atomic(
        address tokenIn,
        uint256 amountIn,
        uint256 minHardAssetOut,
        uint256 minSharesOut,
        address recipient,
        bytes calldata swapCalldata
    ) external override nonReentrant returns (uint256 shares) {
        if (amountIn == 0) revert ZeroAmount();
        if (tokenIn == address(0) || recipient == address(0)) revert ZeroAddress();

        uint256 ethBefore = address(this).balance;
        if (!IERC20Minimal(tokenIn).transferFrom(msg.sender, address(this), amountIn)) revert SwapExecutionFailed();
        if (!IERC20Minimal(tokenIn).approve(dexRouter, amountIn)) revert SwapExecutionFailed();

        (bool ok, ) = dexRouter.call(swapCalldata);
        if (!ok) revert SwapExecutionFailed();
        if (IERC20Minimal(tokenIn).balanceOf(address(this)) != 0) revert SwapExecutionFailed();

        uint256 hardAssetReceived = address(this).balance - ethBefore;
        if (hardAssetReceived < minHardAssetOut || hardAssetReceived == 0) revert InsufficientOutput();

        shares = _processMint(recipient, hardAssetReceived, minSharesOut);
        emit AtomicSwapDeposited(tokenIn, recipient, amountIn, hardAssetReceived, shares);
    }

    function redeemNative(uint256 shares, address recipient, uint256 minHardAssetOut) external override nonReentrant returns (uint256 netOut) {
        if (shares == 0) revert ZeroAmount();
        if (recipient == address(0)) revert ZeroAddress();
        if (balanceOf[msg.sender] < shares) revert InsufficientOutput();

        uint256 grossHardAsset = (shares * address(this).balance) / totalSupply;
        uint256 feeBps = previewExitFeeBps(msg.sender);
        uint256 feeOut = (grossHardAsset * feeBps) / BPS_DENOMINATOR;
        netOut = grossHardAsset - feeOut;
        if (netOut < minHardAssetOut) revert InsufficientOutput();

        balanceOf[msg.sender] -= shares;
        totalSupply -= shares;
        if (balanceOf[msg.sender] == 0) weightedEntryTimestamp[msg.sender] = 0;

        if (feeOut > 0) {
            (bool feeOk, ) = treasury.call{value: feeOut}("");
            if (!feeOk) revert NativeTransferFailed();
        }
        (bool userOk, ) = recipient.call{value: netOut}("");
        if (!userOk) revert NativeTransferFailed();

        emit Redeemed(msg.sender, recipient, shares, netOut, feeOut);
    }

    function previewEntryFeeBps(uint256 incomingHardAsset) public view override returns (uint256 feeBps) {
        uint256 reserve = address(this).balance;
        if (reserve == 0 || totalSupply == 0) return BASE_ENTRY_FEE_BPS;

        uint256 activeInflow = (block.timestamp >= windowStartTimestamp + WINDOW_DURATION) ? 0 : windowNetInflow;
        uint256 cumulativeWindowInflow = activeInflow + incomingHardAsset;

        uint256 slopePremium = (cumulativeWindowInflow * 500) / reserve;
        uint256 whaleRatioPremium = (incomingHardAsset * 1_000) / reserve;
        feeBps = BASE_ENTRY_FEE_BPS + slopePremium + whaleRatioPremium;
        if (feeBps > MAX_ENTRY_FEE_BPS) feeBps = MAX_ENTRY_FEE_BPS;
    }

    function previewExitFeeBps(address account) public view override returns (uint256 feeBps) {
        uint256 entryTs = weightedEntryTimestamp[account];
        if (entryTs == 0 || block.timestamp <= entryTs) return EARLY_EXIT_FEE_BPS;
        uint256 heldDuration = block.timestamp - entryTs;
        if (heldDuration < 7 days) return EARLY_EXIT_FEE_BPS;
        if (heldDuration < 90 days) return STANDARD_EXIT_FEE_BPS;
        return MATURE_EXIT_FEE_BPS;
    }

    function _depositNative(address recipient, uint256 amount, uint256 minSharesOut) internal returns (uint256 shares) {
        if (amount == 0) revert ZeroAmount();
        if (recipient == address(0)) revert ZeroAddress();
        shares = _processMint(recipient, amount, minSharesOut);
    }

    function _processMint(address recipient, uint256 incomingAmount, uint256 minSharesOut) internal returns (uint256 shares) {
        uint256 reserveBefore = address(this).balance - incomingAmount;
        uint256 feeBps = _previewEntryFeeWithReserve(incomingAmount, reserveBefore);
        uint256 feeOut = (incomingAmount * feeBps) / BPS_DENOMINATOR;
        uint256 netHardAsset = incomingAmount - feeOut;

        if (block.timestamp >= windowStartTimestamp + WINDOW_DURATION) {
            windowStartTimestamp = block.timestamp;
            windowNetInflow = netHardAsset;
        } else {
            windowNetInflow += netHardAsset;
        }

        shares = (totalSupply == 0 || reserveBefore == 0) ? netHardAsset : (netHardAsset * totalSupply) / reserveBefore;
        if (shares < minSharesOut || shares == 0) revert InsufficientOutput();

        uint256 prevBal = balanceOf[recipient];
        weightedEntryTimestamp[recipient] = prevBal == 0
            ? block.timestamp
            : ((prevBal * weightedEntryTimestamp[recipient]) + (shares * block.timestamp)) / (prevBal + shares);

        totalSupply += shares;
        balanceOf[recipient] = prevBal + shares;

        if (feeOut > 0) {
            (bool feeOk, ) = treasury.call{value: feeOut}("");
            if (!feeOk) revert NativeTransferFailed();
        }
        emit Deposited(recipient, netHardAsset, shares, feeOut);
    }

    function _previewEntryFeeWithReserve(uint256 incoming, uint256 reserveBefore) internal view returns (uint256 feeBps) {
        if (reserveBefore == 0 || totalSupply == 0) return BASE_ENTRY_FEE_BPS;
        uint256 activeInflow = (block.timestamp >= windowStartTimestamp + WINDOW_DURATION) ? 0 : windowNetInflow;
        uint256 slopePremium = ((activeInflow + incoming) * 500) / reserveBefore;
        uint256 whaleRatioPremium = (incoming * 1_000) / reserveBefore;
        feeBps = BASE_ENTRY_FEE_BPS + slopePremium + whaleRatioPremium;
        if (feeBps > MAX_ENTRY_FEE_BPS) feeBps = MAX_ENTRY_FEE_BPS;
    }

    function approve(address spender, uint256 amount) external returns (bool) {
        allowance[msg.sender][spender] = amount;
        return true;
    }

    function transfer(address to, uint256 amount) external returns (bool) {
        return _transfer(msg.sender, to, amount);
    }

    function transferFrom(address from, address to, uint256 amount) external returns (bool) {
        uint256 allowed = allowance[from][msg.sender];
        if (allowed != type(uint256).max) allowance[from][msg.sender] = allowed - amount;
        return _transfer(from, to, amount);
    }

    function _transfer(address from, address to, uint256 amount) internal returns (bool) {
        if (to == address(0)) revert ZeroAddress();
        balanceOf[from] -= amount;
        uint256 destPrev = balanceOf[to];
        uint256 srcTs = weightedEntryTimestamp[from];
        weightedEntryTimestamp[to] = destPrev == 0 ? srcTs : ((destPrev * weightedEntryTimestamp[to]) + (amount * srcTs)) / (destPrev + amount);
        balanceOf[to] = destPrev + amount;
        if (balanceOf[from] == 0) weightedEntryTimestamp[from] = 0;
        return true;
    }
}
