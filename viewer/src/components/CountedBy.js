import { ButtonGroup, Button } from 'react-bootstrap';

//	the switch of a chart of artifacts: counted per level or per category
//
//	The level is where the head puts an artifact, the category what it holds.
//	Extracted data puts every file on d1, the level of the documents, so per
//	level its chart is one bar; generated data gives each artifact the level
//	of what it holds. Per category the two can be read side by side.
//
//	On the screen only: a picture is headed by its scope and titled by what it
//	counts, and a switch in it could not be pressed.
//
// @implements SR_36@3.1.1, SR_84@2.1.1
export default function CountedBy({ by, onChange }) {

  return (
    <ButtonGroup size="sm" aria-label="counted by" style={{ margin: '0 0 0.5rem 0' }}>
      {['level', 'category'].map((each) => (
        <Button key={each} variant={by === each ? 'primary' : 'outline-primary'}
          aria-pressed={by === each} onClick={() => onChange(each)}>
          per {each}
        </Button>
      ))}
    </ButtonGroup>
  );
}
