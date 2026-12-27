"""A different RTSP service must not make the bridge appear healthy."""
import socket
import sys
from pathlib import Path
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "src"))
from rtsp_manager import RtspManager
from paths import RTSP_PORT


def test_foreign_listener():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        listener.listen()
        bridge = RtspManager(Path.cwd())
        bridge.port = listener.getsockname()[1]
        assert not bridge.running()
        try:
            bridge.start(bridge.port)
        except RuntimeError as error:
            assert "Cannot bind RTSP port" in str(error)
        else:
            raise AssertionError("Unexpected engine start")


def test_engine_port():
    bridge = RtspManager(Path.cwd())
    assert bridge.port == RTSP_PORT
    with patch("rtsp_manager.socket.socket"), patch.object(bridge, "ensure_binary", return_value="test"), patch("rtsp_manager.subprocess.Popen") as launch, patch("rtsp_manager.threading.Thread"):
        bridge.start()
        assert launch.call_args.args[0][-2:] == ["--port", str(RTSP_PORT)]
        launch.return_value.poll.return_value = None
        assert bridge.running()
        launch.return_value.poll.return_value = 1
        assert not bridge.running()


if __name__ == "__main__":
    test_foreign_listener()
    test_engine_port()
    print("RTSP port checks passed", RTSP_PORT)
