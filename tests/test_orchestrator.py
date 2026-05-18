import json
import pytest
from unittest.mock import AsyncMock, MagicMock, patch

from orchestrator.orchestrator import Orchestrator


@pytest.fixture
def orchestrator():
    orch = Orchestrator(nats_url="nats://test:4222", max_retries=3, timeout=5)
    orch.nc = MagicMock()
    orch.nc.publish = AsyncMock()
    orch.nc.subscribe = AsyncMock()
    return orch


@pytest.mark.asyncio
async def test_orchestrator_connect(orchestrator):
    with patch("nats.connect", AsyncMock(return_value=orchestrator.nc)):
        await orchestrator.connect()
        assert orchestrator.nc is not None


@pytest.mark.asyncio
async def test_process_ticket_timeout(orchestrator):
    with patch("nats.connect", AsyncMock(return_value=orchestrator.nc)):
        await orchestrator.connect()
        ticket = {"subject": "Test", "description": "Test", "customer": "test@test.com"}
        with pytest.raises(TimeoutError):
            await orchestrator.process_ticket(ticket)


@pytest.mark.asyncio
async def test_on_classified_updates_metrics(orchestrator):
    with patch("nats.connect", AsyncMock(return_value=orchestrator.nc)):
        await orchestrator.connect()
        msg = MagicMock()
        msg.data.decode.return_value = json.dumps({
            "ticket_id": "TKT-001",
            "category": "network",
            "priority": "high"
        })
        await orchestrator.on_classified(msg)
        assert orchestrator.nc.publish.called


@pytest.mark.asyncio
async def test_on_kb_found_publishes_to_response_gen(orchestrator):
    with patch("nats.connect", AsyncMock(return_value=orchestrator.nc)):
        await orchestrator.connect()
        msg = MagicMock()
        msg.data.decode.return_value = json.dumps({
            "ticket_id": "TKT-001",
            "articles": [{"id": "KB-001", "title": "Test", "relevance": 0.9}],
            "found": True
        })
        await orchestrator.on_kb_found(msg)
        calls = [str(c) for c in orchestrator.nc.publish.call_args_list]
        assert any("tasks.response_gen" in c for c in calls)


@pytest.mark.asyncio
async def test_on_response_sets_result(orchestrator):
    with patch("nats.connect", AsyncMock(return_value=orchestrator.nc)):
        await orchestrator.connect()
        ticket_id = "TKT-001"
        future = asyncio.Future()
        orchestrator.results[f"ticket_{ticket_id}"] = future
        msg = MagicMock()
        msg.data.decode.return_value = json.dumps({
            "ticket_id": ticket_id,
            "response": "Test response",
            "confidence": 0.95,
            "requires_review": False
        })
        await orchestrator.on_response(msg)
        result = await future
        data = json.loads(result)
        assert data["response"] == "Test response"


@pytest.mark.asyncio
async def test_metrics_tracking(orchestrator):
    with patch("nats.connect", AsyncMock(return_value=orchestrator.nc)):
        await orchestrator.connect()
        orchestrator.metrics["tasks_submitted"] = 5
        orchestrator.metrics["tasks_completed"] = 3
        orchestrator.metrics["tasks_failed"] = 1
        orchestrator.metrics["tasks_retried"] = 2
        metrics = orchestrator.get_metrics()
        assert metrics["tasks_submitted"] == 5
        assert metrics["tasks_completed"] == 3
        assert metrics["tasks_failed"] == 1
        assert metrics["tasks_retried"] == 2


@pytest.mark.asyncio
async def test_orchestrator_close(orchestrator):
    orchestrator.nc = MagicMock()
    orchestrator.nc.close = AsyncMock()
    await orchestrator.close()
    orchestrator.nc.close.assert_called_once()
