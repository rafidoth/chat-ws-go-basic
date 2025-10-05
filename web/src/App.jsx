import React, { useState, useCallback, useEffect } from "react";
import useWebSocket, { ReadyState } from "react-use-websocket";
import { Box, Flex, Button, Text, Badge, TextArea } from "@radix-ui/themes";

const App = () => {
  const [username, setUsername] = useState("");
  const [joined, setJoined] = useState(false);
  if (joined) {
    return <SocketDemo username={username} />;
  }
  return (
    <Flex
      direction="column"
      align="center"
      justify="center"
      height="100vh"
      gap="4"
    >
      <TextArea
        onChange={(e) => setUsername(e.target.value)}
        placeholder={"username"}
      ></TextArea>
      <Button variant="soft" onClick={() => setJoined(true)}>
        Join
      </Button>
    </Flex>
  );
};

const SocketDemo = ({ username }) => {
  const socketUrl = "ws://localhost:9999/ws";
  const [messageHistory, setMessageHistory] = useState([]);
  const [typedMsg, setTypedMsg] = useState("");
  const [users, setUsers] = useState([]);

  const { sendMessage, lastJsonMessage, readyState } = useWebSocket(socketUrl);

  useEffect(() => {
    if (lastJsonMessage !== null) {
      console.log("Received message:", lastJsonMessage);
      const evt = lastJsonMessage.action;
      if (evt === "on_connect") {
        sendMessage(
          JSON.stringify({
            action: "user_joined",
            username: username,
            message: "",
          }),
        );
      } else if (evt === "list_users") {
        setUsers(lastJsonMessage.users);
      } else {
        setMessageHistory((prev) => [...prev, lastJsonMessage]);
      }
    }
  }, [lastJsonMessage]);

  // const handleClickSendMessage = useCallback(
  //   () =>
  //     sendMessage({
  //       message: typedMsg,
  //       action: "message",
  //       username: username,
  //     }),
  //   [],
  // );
  //
  const handleClickSendMessage = () => {
    setTypedMsg("");
    const msg = {
      message: typedMsg,
      action: "user_message",
      username: username,
    };
    sendMessage(JSON.stringify(msg));
  };

  const connectionStatus = {
    [ReadyState.CONNECTING]: "Connecting",
    [ReadyState.OPEN]: "Open",
    [ReadyState.CLOSING]: "Closing",
    [ReadyState.CLOSED]: "Closed",
    [ReadyState.UNINSTANTIATED]: "Uninstantiated",
  }[readyState];
  console.log("messageHistory", messageHistory);

  return (
    <Flex direction="column" width="600px">
      <Text>
        Websocket <Badge variant="soft"> {connectionStatus} </Badge>
      </Text>

      <Text size="3" weight="bold">
        I am {username}
      </Text>
      <Text size="6" weight="bold">
        {" "}
        Chat{" "}
      </Text>
      <Flex justify="between">
        <Flex direction="column" gap="2">
          {messageHistory &&
            messageHistory.map((message, idx) => (
              <Flex key={idx} gap="2">
                <Badge variant="soft">{message.username}</Badge>
                <Text>{message.message}</Text>
              </Flex>
            ))}
        </Flex>
        <Flex direction="column" gap="2">
          <Text size="2"> Online Users </Text>
          {users.map((user, idx) => (
            <Flex gap="2" justify={"center"} align={"center"}>
              <Box
                width={"10px"}
                height={"10px"}
                radius={"full"}
                style={{ backgroundColor: "green", borderRadius: "100px" }}
              ></Box>
              <Text key={idx}> {user} </Text>
            </Flex>
          ))}
        </Flex>
      </Flex>
      <TextArea
        value={typedMsg}
        placeholder="type message"
        onChange={(e) => setTypedMsg(e.target.value)}
        onKeyPress={(e) => {}}
      ></TextArea>
      <Flex width="100px">
        <Button
          variant="soft"
          onClick={handleClickSendMessage}
          disabled={readyState !== ReadyState.OPEN}
        >
          Send
        </Button>
      </Flex>
    </Flex>
  );
};
export default App;
