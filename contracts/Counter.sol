// SPDX-License-Identifier: MIT
pragma solidity 0.8.30;

/// @title Counter
/// @author solidty-homework5
/// @notice 一个最小可用的计数器教学合约：任何人都可以递增/递减计数。
///         非生产实现：无权限控制、无暂停、无升级机制，仅用于演示
///         abigen 绑定与 Go 客户端交互。
/// @dev count 是“当前值”语义（非历史累计值）；每次 increment 恰好 +1。
contract Counter {
    /// @notice 当前计数值。
    uint256 public count;

    /// @notice 计数被递增时发出。
    /// @param caller 触发本次递增的调用者地址。
    /// @param newValue 递增后的新计数值。
    event CounterIncremented(address indexed caller, uint256 newValue);

    /// @notice 计数被递减时发出。
    /// @param caller 触发本次递减的调用者地址。
    /// @param newValue 递减后的新计数值。
    event CounterDecremented(address indexed caller, uint256 newValue);

    /// @notice 试图把计数减到负数（下溢）时 revert。
    /// @param current 递减前的当前计数值。
    error Counter__DecrementUnderflow(uint256 current);

    /// @param initialCount 部署时的初始计数值。
    constructor(uint256 initialCount) {
        count = initialCount;
    }

    /// @notice 将计数加一。
    /// @dev 任何人可调用；无重入风险（无外部调用、状态更新后即结束）。
    function increment() external {
        count += 1;
        emit CounterIncremented(msg.sender, count);
    }

    /// @notice 将计数减一。
    /// @dev 当 count == 0 时以 Counter__DecrementUnderflow revert（Solidity 0.8+
    ///      的 checked arithmetic 保证不会静默下溢）。
    function decrement() external {
        if (count == 0) {
            revert Counter__DecrementUnderflow(count);
        }
        count -= 1;
        emit CounterDecremented(msg.sender, count);
    }
}
