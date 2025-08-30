// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract Counter {
    // 计数变量
    uint256 private count;

    // 定义事件
    event Increment(address indexed caller, uint256 newValue);
    event Decrement(address indexed caller, uint256 newValue);
    event Reset(address indexed caller, uint256 newValue);

    // 自增
    function increment() public {
        count += 1;
        emit Increment(msg.sender, count);
    }

    // 自减
    function decrement() public {
        require(count > 0, "Counter: cannot decrement below 0");
        count -= 1;
        emit Decrement(msg.sender, count);
    }

    // 重置
    function reset() public {
        count = 0;
        emit Reset(msg.sender, count);
    }

    // 读取计数
    function getCount() public view returns (uint256) {
        return count;
    }
}
