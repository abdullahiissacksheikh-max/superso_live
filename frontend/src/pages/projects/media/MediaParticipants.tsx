import ParticipantDirectory from './ParticipantDirectory';

/** All participants of the project (GET /participants) with host moderation. */
export default function MediaParticipantsPage() {
  return (
    <ParticipantDirectory
      title="Participants"
      subtitle="Everyone who joined a session in this project"
    />
  );
}
