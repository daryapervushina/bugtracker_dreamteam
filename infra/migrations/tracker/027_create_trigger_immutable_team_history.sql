CREATE TRIGGER immutable_team_history BEFORE UPDATE OR DELETE ON team_events FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();
