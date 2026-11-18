CREATE TRIGGER immutable_history BEFORE UPDATE OR DELETE ON history_events FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();
