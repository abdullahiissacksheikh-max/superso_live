import ParticipantDirectory from './ParticipantDirectory';

/** Subscribers: GET /participants?is_publisher=false. */
export default function MediaSubscribersPage() {
  return (
    <ParticipantDirectory
      title="Subscribers"
      subtitle="Receive-only participants (is_publisher = false)"
      isPublisher={false}
    />
  );
}
