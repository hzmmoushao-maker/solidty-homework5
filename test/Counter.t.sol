// SPDX-License-Identifier: MIT
pragma solidity 0.8.30;

import {Test} from "forge-std/Test.sol";
import {Counter} from "../contracts/Counter.sol";

/// @title Counter 合约的单元测试。
/// @dev 覆盖：初始值、increment/decrement 成功路径、下溢 revert、事件断言。
contract CounterTest is Test {
    Counter internal counter;

    uint256 internal constant INITIAL_COUNT = 42;

    function setUp() public {
        counter = new Counter(INITIAL_COUNT);
    }

    // ------------------------------------------------------------------
    // 构造函数 / 初始状态
    // ------------------------------------------------------------------

    function test_InitialCount() public view {
        assertEq(counter.count(), INITIAL_COUNT, "initial count mismatch");
    }

    function testFuzz_InitialCount(uint256 initialCount) public {
        Counter c = new Counter(initialCount);
        assertEq(c.count(), initialCount);
    }

    // ------------------------------------------------------------------
    // increment
    // ------------------------------------------------------------------

    function test_Increment() public {
        counter.increment();
        assertEq(counter.count(), INITIAL_COUNT + 1, "count should +1 after increment");
    }

    function test_Increment_EmitsEvent() public {
        vm.prank(alice);
        vm.expectEmit(true, true, true, true);
        emit Counter.CounterIncremented(alice, INITIAL_COUNT + 1);
        counter.increment();
    }

    function test_Increment_Twice() public {
        counter.increment();
        counter.increment();
        assertEq(counter.count(), INITIAL_COUNT + 2);
    }

    function testFuzz_Increment_FromArbitraryCaller(address caller) public {
        vm.prank(caller);
        counter.increment();
        assertEq(counter.count(), INITIAL_COUNT + 1);
    }

    // ------------------------------------------------------------------
    // decrement
    // ------------------------------------------------------------------

    function test_Decrement() public {
        counter.decrement();
        assertEq(counter.count(), INITIAL_COUNT - 1, "count should -1 after decrement");
    }

    function test_Decrement_EmitsEvent() public {
        vm.prank(alice);
        vm.expectEmit(true, true, true, true);
        emit Counter.CounterDecremented(alice, INITIAL_COUNT - 1);
        counter.decrement();
    }

    // ------------------------------------------------------------------
    // 下溢保护
    // ------------------------------------------------------------------

    function test_Decrement_Underflow_Reverts() public {
        Counter zeroCounter = new Counter(0);
        vm.expectRevert(
            abi.encodeWithSelector(Counter.Counter__DecrementUnderflow.selector, 0)
        );
        zeroCounter.decrement();
    }

    function test_Decrement_ToZeroThenUnderflow() public {
        Counter oneCounter = new Counter(1);
        oneCounter.decrement();
        assertEq(oneCounter.count(), 0);
        vm.expectRevert(
            abi.encodeWithSelector(Counter.Counter__DecrementUnderflow.selector, 0)
        );
        oneCounter.decrement();
    }

    // ------------------------------------------------------------------
    // helpers
    // ------------------------------------------------------------------

    address internal alice = makeAddr("alice");
}
