import ParticipantDirectory from './ParticipantDirectory';

/** Publishers: GET /participants?is_publisher=true. */
export default function MediaPublishersPage() {
  return (
    <ParticipantDirectory
      title="Publishers"
      subtitle="Participants allowed to publish media (is_publisher = true)"
      isPublisher
    />
  );
}
